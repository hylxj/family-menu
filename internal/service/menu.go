package service

import (
	"database/sql"
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
	"strings"
	"time"

	"family-menu/internal/model"
)

type MenuService struct {
	db *sql.DB
}

func NewMenuService(db *sql.DB) *MenuService {
	return &MenuService{db: db}
}

type familyPreference struct {
	maxSpicyLevel      int
	allergyIngredients []string
}

// SwapDish 换一道菜
func (s *MenuService) SwapDish(category string, excludeDishIDs []int64, spicyLevel int) (*model.Dish, error) {
	rows, err := s.db.Query(`SELECT id, name, category, spicy_level, cook_time, kid_friendly, elder_friendly,
		description, tags, is_active, sort_order, created_at, updated_at, deleted
		FROM dish WHERE deleted = 0 AND is_active = 1 AND category = ? ORDER BY id ASC`, category)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var all []model.Dish
	for rows.Next() {
		d, err := scanDish(rows)
		if err != nil {
			return nil, err
		}
		all = append(all, d)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(all) == 0 {
		return nil, NewBizError(500, "该分类下没有可用菜: "+category)
	}

	exclude := make(map[int64]bool, len(excludeDishIDs))
	for _, id := range excludeDishIDs {
		exclude[id] = true
	}

	var candidates []model.Dish
	for _, d := range all {
		if d.SpicyLevel <= spicyLevel && !exclude[d.ID] {
			candidates = append(candidates, d)
		}
	}

	// 排除最近 14 天吃过的
	if len(candidates) > 0 {
		recent, err := s.recentDishIDs(14)
		if err == nil && len(recent) > 0 {
			var fresh []model.Dish
			for _, d := range candidates {
				if !recent[d.ID] {
					fresh = append(fresh, d)
				}
			}
			if len(fresh) > 0 {
				candidates = fresh
			}
		}
	}

	if len(candidates) == 0 {
		candidates = all
	}
	picked := candidates[rand.IntN(len(candidates))]
	return &picked, nil
}

// GenerateWeekMenu 生成一周菜单与购物清单
func (s *MenuService) GenerateWeekMenu(startDate time.Time, days, historyDays int) (*model.WeekMenuVO, error) {
	if days <= 0 {
		days = 7
	}
	if historyDays <= 0 {
		historyDays = 14
	}

	pref, err := s.loadFamilyPreference()
	if err != nil {
		return nil, err
	}

	allDishes, err := s.loadAllActiveDishes()
	if err != nil {
		return nil, err
	}
	if len(allDishes) == 0 {
		return nil, NewBizError(404, "菜谱库为空，请先录入菜谱")
	}

	recent, err := s.recentDishIDs(historyDays)
	if err != nil {
		return nil, err
	}

	ingNamesByDish, err := s.preloadIngredientNames(allDishes)
	if err != nil {
		return nil, err
	}

	filterDishes := func(ignoreHistory bool) []model.Dish {
		var out []model.Dish
		for _, d := range allDishes {
			if !ignoreHistory && recent[d.ID] {
				continue
			}
			if d.SpicyLevel > pref.maxSpicyLevel {
				continue
			}
			if containsAnyAllergen(ingNamesByDish[d.ID], pref.allergyIngredients) {
				continue
			}
			out = append(out, d)
		}
		return out
	}

	candidates := filterDishes(false)
	if len(candidates) < days*3 {
		candidates = filterDishes(true)
	}

	byCat := make(map[string][]model.Dish)
	for _, d := range candidates {
		byCat[d.Category] = append(byCat[d.Category], d)
	}

	// 凉菜不参与 history 过滤
	var coldPool []model.Dish
	for _, d := range allDishes {
		if d.Category == "凉菜" && d.SpicyLevel <= pref.maxSpicyLevel &&
			!containsAnyAllergen(ingNamesByDish[d.ID], pref.allergyIngredients) {
			coldPool = append(coldPool, d)
		}
	}
	if len(coldPool) < days {
		return nil, NewBizError(500, fmt.Sprintf("凉菜不足：当前 %d 道（辣度上限=%d），需要 %d 道（每天一道）",
			len(coldPool), pref.maxSpicyLevel, days))
	}
	byCat["凉菜"] = coldPool

	minNeed := days
	if minNeed > 3 {
		minNeed = 3
	}
	if len(byCat["主荤"]) < minNeed {
		return nil, NewBizError(500, fmt.Sprintf("主荤菜不足：当前 %d 道（辣度上限=%d），需要 %d 道。请录入更多主荤菜，或调整家庭成员辣度上限",
			len(byCat["主荤"]), pref.maxSpicyLevel, minNeed))
	}
	if len(byCat["素菜"]) < minNeed {
		return nil, NewBizError(500, fmt.Sprintf("素菜不足：当前 %d 道（辣度上限=%d），需要 %d 道",
			len(byCat["素菜"]), pref.maxSpicyLevel, minNeed))
	}

	dayMenus := make([]model.DayMenu, 0, days)
	var allDishIDSet = make(map[int64]bool)

	for i := 0; i < days; i++ {
		dt := startDate.AddDate(0, 0, i)
		dateStr := dt.Format("2006-01-02")

		mainDish := pickByRotation(byCat["主荤"], i)
		sideDish := pickByRotation(byCat["素菜"], i+days)
		soupDish := pickFromList(byCat["汤"], i)
		coldDish := pickFromList(byCat["凉菜"], i)

		var all []*model.Dish
		for _, d := range []*model.Dish{mainDish, sideDish, soupDish, coldDish} {
			if d != nil {
				all = append(all, d)
				allDishIDSet[d.ID] = true
			}
		}

		dayMenus = append(dayMenus, model.DayMenu{
			Date:      dateStr,
			Weekday:   weekdayCN(dateStr),
			MainDish:  mainDish,
			SideDish:  sideDish,
			SoupDish:  soupDish,
			ColdDish:  coldDish,
			AllDishes: all,
		})
	}

	// 平衡辣度：一周爆辣不超过 2 次
	balanceSpicy(dayMenus)

	allIDs := make([]int64, 0, len(allDishIDSet))
	for id := range allDishIDSet {
		allIDs = append(allIDs, id)
	}
	ingByDish, err := s.loadIngredientsByDish(allIDs)
	if err != nil {
		return nil, err
	}

	shoppingList := aggregateShoppingList(dayMenus, ingByDish, startDate)

	return &model.WeekMenuVO{
		StartDate:    startDate.Format("2006-01-02"),
		EndDate:      startDate.AddDate(0, 0, days-1).Format("2006-01-02"),
		DayMenus:     dayMenus,
		ShoppingList: shoppingList,
	}, nil
}

func (s *MenuService) loadFamilyPreference() (*familyPreference, error) {
	rows, err := s.db.Query(`SELECT spicy_max, allergies FROM family_member WHERE deleted = 0 AND is_active = 1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pref := &familyPreference{maxSpicyLevel: 3}
	seenAllergy := make(map[string]bool)

	for rows.Next() {
		var spicy sql.NullInt64
		var allergies sql.NullString
		if err := rows.Scan(&spicy, &allergies); err != nil {
			return nil, err
		}
		if spicy.Valid && int(spicy.Int64) < pref.maxSpicyLevel {
			pref.maxSpicyLevel = int(spicy.Int64)
		}
		if allergies.Valid && strings.TrimSpace(allergies.String) != "" {
			for _, part := range strings.Split(allergies.String, ",") {
				t := strings.TrimSpace(part)
				if t != "" && !seenAllergy[t] {
					seenAllergy[t] = true
					pref.allergyIngredients = append(pref.allergyIngredients, t)
				}
			}
		}
	}
	return pref, rows.Err()
}

func (s *MenuService) loadAllActiveDishes() ([]model.Dish, error) {
	rows, err := s.db.Query(`SELECT id, name, category, spicy_level, cook_time, kid_friendly, elder_friendly,
		description, tags, is_active, sort_order, created_at, updated_at, deleted
		FROM dish WHERE deleted = 0 AND is_active = 1 ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.Dish
	for rows.Next() {
		d, err := scanDish(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, d)
	}
	return list, rows.Err()
}

func (s *MenuService) recentDishIDs(historyDays int) (map[int64]bool, error) {
	since := time.Now().AddDate(0, 0, -historyDays).Format("2006-01-02")
	rows, err := s.db.Query(`SELECT DISTINCT mrd.dish_id
		FROM meal_record_dish mrd
		JOIN meal_record mr ON mr.id = mrd.meal_record_id
		WHERE mr.deleted = 0 AND mr.meal_date >= ?`, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make(map[int64]bool)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		res[id] = true
	}
	return res, rows.Err()
}

func (s *MenuService) preloadIngredientNames(dishes []model.Dish) (map[int64]map[string]bool, error) {
	if len(dishes) == 0 {
		return map[int64]map[string]bool{}, nil
	}
	args := make([]any, len(dishes))
	for i, d := range dishes {
		args[i] = d.ID
	}
	rows, err := s.db.Query(`SELECT dish_id, name FROM dish_ingredient WHERE dish_id IN (`+placeholders(len(args))+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make(map[int64]map[string]bool)
	for rows.Next() {
		var dishID int64
		var name sql.NullString
		if err := rows.Scan(&dishID, &name); err != nil {
			return nil, err
		}
		if !name.Valid || strings.TrimSpace(name.String) == "" {
			continue
		}
		if res[dishID] == nil {
			res[dishID] = make(map[string]bool)
		}
		res[dishID][strings.TrimSpace(name.String)] = true
	}
	return res, rows.Err()
}

func (s *MenuService) loadIngredientsByDish(dishIDs []int64) (map[int64][]model.DishIngredient, error) {
	if len(dishIDs) == 0 {
		return map[int64][]model.DishIngredient{}, nil
	}
	args := make([]any, len(dishIDs))
	for i, id := range dishIDs {
		args[i] = id
	}
	rows, err := s.db.Query(`SELECT id, dish_id, name, amount, unit, category, is_optional, sort_order
		FROM dish_ingredient WHERE dish_id IN (`+placeholders(len(args))+`) ORDER BY sort_order ASC, id ASC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make(map[int64][]model.DishIngredient)
	for rows.Next() {
		ing, err := scanIngredient(rows)
		if err != nil {
			return nil, err
		}
		res[ing.DishID] = append(res[ing.DishID], ing)
	}
	return res, rows.Err()
}

func containsAnyAllergen(ingNames map[string]bool, allergens []string) bool {
	if len(allergens) == 0 || len(ingNames) == 0 {
		return false
	}
	for _, a := range allergens {
		if ingNames[a] {
			return true
		}
	}
	return false
}

func pickByRotation(pool []model.Dish, offset int) *model.Dish {
	if len(pool) == 0 {
		return nil
	}
	var picked model.Dish
	if rand.IntN(100) < 20 {
		picked = pool[rand.IntN(len(pool))]
	} else {
		picked = pool[offset%len(pool)]
	}
	return &picked
}

func pickFromList(pool []model.Dish, offset int) *model.Dish {
	if len(pool) == 0 {
		return nil
	}
	picked := pool[(offset+rand.IntN(3))%len(pool)]
	return &picked
}

func balanceSpicy(dayMenus []model.DayMenu) {
	spicyCount := 0
	for _, d := range dayMenus {
		if d.MainDish != nullDish() && d.MainDish != nil && d.MainDish.SpicyLevel >= 3 {
			spicyCount++
		}
	}
	if spicyCount > 2 {
		toReplace := spicyCount - 2
		for i := len(dayMenus) - 1; i >= 0 && toReplace > 0; i-- {
			if dayMenus[i].MainDish != nil && dayMenus[i].MainDish.SpicyLevel >= 3 {
				dayMenus[i].MainDish.SpicyLevel = 1
				toReplace--
			}
		}
	}
}

func nullDish() *model.Dish { return nil }

func aggregateShoppingList(dayMenus []model.DayMenu, ingByDish map[int64][]model.DishIngredient, startDate time.Time) *model.ShoppingListVO {
	type merged struct {
		name     string
		amount   float64
		unit     string
		category string
		usedIn   []string
		usedSet  map[string]bool
	}
	mergedMap := make(map[string]*merged)
	var keys []string

	for _, day := range dayMenus {
		for _, dish := range day.AllDishes {
			if dish == nil {
				continue
			}
			for _, ing := range ingByDish[dish.ID] {
				unit := ""
				if ing.Unit != nil {
					unit = *ing.Unit
				}
				cat := "其他"
				if ing.Category != nil && strings.TrimSpace(*ing.Category) != "" {
					cat = strings.TrimSpace(*ing.Category)
				}
				key := ing.Name + "|" + unit
				m, ok := mergedMap[key]
				if !ok {
					m = &merged{
						name:     ing.Name,
						unit:     unit,
						category: cat,
						usedSet:  make(map[string]bool),
					}
					mergedMap[key] = m
					keys = append(keys, key)
				}
				if ing.Amount != nil {
					m.amount += *ing.Amount
				}
				if !m.usedSet[dish.Name] {
					m.usedSet[dish.Name] = true
					m.usedIn = append(m.usedIn, dish.Name)
				}
			}
		}
	}

	grouped := make(map[string][]model.ShoppingListItem)
	for _, key := range keys {
		m := mergedMap[key]
		amt := math.Round(m.amount*100) / 100
		grouped[m.category] = append(grouped[m.category], model.ShoppingListItem{
			Name:   m.name,
			Amount: amt,
			Unit:   m.unit,
			UsedIn: strings.Join(m.usedIn, ", "),
		})
	}

	catOrder := []string{"蔬菜", "肉类", "水产", "主食", "调料", "其他"}
	icons := map[string]string{
		"蔬菜": "🥬",
		"肉类": "🥩",
		"水产": "🐟",
		"主食": "🌾",
		"调料": "🧂",
		"其他": "📦",
	}

	groups := make([]model.IngredientGroup, 0)
	for _, cat := range catOrder {
		items := grouped[cat]
		if len(items) == 0 {
			continue
		}
		sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
		groups = append(groups, model.IngredientGroup{
			Category: cat,
			Icon:     icons[cat],
			Items:    items,
		})
	}

	return &model.ShoppingListVO{
		StartDate:  startDate.Format("2006-01-02"),
		EndDate:    startDate.AddDate(0, 0, len(dayMenus)-1).Format("2006-01-02"),
		Groups:     groups,
		TotalCount: len(mergedMap),
	}
}

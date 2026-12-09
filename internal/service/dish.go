package service

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"family-menu/internal/model"
)

type BizError struct {
	Code    int
	Message string
}

func (e *BizError) Error() string { return e.Message }

func NewBizError(code int, msg string) error {
	return &BizError{Code: code, Message: msg}
}

type DishService struct {
	db *sql.DB
}

func NewDishService(db *sql.DB) *DishService {
	return &DishService{db: db}
}

func (s *DishService) List(category, keyword string) ([]model.Dish, error) {
	query := `SELECT id, name, category, spicy_level, cook_time, kid_friendly, elder_friendly,
		description, tags, is_active, sort_order, created_at, updated_at, deleted
		FROM dish WHERE deleted = 0 AND is_active = 1`
	var args []any
	if strings.TrimSpace(category) != "" {
		query += " AND category = ?"
		args = append(args, strings.TrimSpace(category))
	}
	if strings.TrimSpace(keyword) != "" {
		query += " AND name LIKE ?"
		args = append(args, "%"+strings.TrimSpace(keyword)+"%")
	}
	query += " ORDER BY sort_order ASC, id ASC"

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.Dish, 0)
	for rows.Next() {
		d, err := scanDish(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, d)
	}
	return list, rows.Err()
}

func (s *DishService) GetDetail(id int64) (*model.DishDetailVO, error) {
	d, err := s.getByID(id)
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, NewBizError(404, "菜谱不存在")
	}

	rows, err := s.db.Query(`SELECT id, dish_id, name, amount, unit, category, is_optional, sort_order
		FROM dish_ingredient WHERE dish_id = ? ORDER BY sort_order ASC, id ASC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ings := make([]model.DishIngredient, 0)
	for rows.Next() {
		ing, err := scanIngredient(rows)
		if err != nil {
			return nil, err
		}
		ings = append(ings, ing)
	}
	return &model.DishDetailVO{Dish: d, Ingredients: ings}, rows.Err()
}

func (s *DishService) Save(req *model.DishRequest) (int64, error) {
	if req == nil || req.Dish == nil {
		return 0, NewBizError(400, "请求参数不能为空")
	}
	dish := req.Dish
	if strings.TrimSpace(dish.Name) == "" {
		return 0, NewBizError(400, "菜名不能为空")
	}
	if len(req.Ingredients) == 0 {
		return 0, NewBizError(500, "食材不能为空")
	}

	// 校验菜名唯一性
	var cnt int
	if dish.ID == 0 {
		if err := s.db.QueryRow("SELECT COUNT(*) FROM dish WHERE deleted = 0 AND name = ?", dish.Name).Scan(&cnt); err != nil {
			return 0, err
		}
	} else {
		if err := s.db.QueryRow("SELECT COUNT(*) FROM dish WHERE deleted = 0 AND name = ? AND id != ?", dish.Name, dish.ID).Scan(&cnt); err != nil {
			return 0, err
		}
	}
	if cnt > 0 {
		return 0, NewBizError(409, "菜名已存在: "+dish.Name)
	}

	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().Format("2006-01-02 15:04:05")
	if dish.CookTime <= 0 {
		dish.CookTime = 30
	}

	var dishID int64
	if dish.ID == 0 {
		res, err := tx.Exec(`INSERT INTO dish
			(name, category, spicy_level, cook_time, kid_friendly, elder_friendly, description, tags, is_active, sort_order, created_at, updated_at, deleted)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, 1, ?, ?, ?, 0)`,
			dish.Name, dish.Category, dish.SpicyLevel, dish.CookTime,
			boolToInt(dish.KidFriendly), boolToInt(dish.ElderFriendly),
			dish.Description, dish.Tags, dish.SortOrder, now, now)
		if err != nil {
			return 0, err
		}
		dishID, err = res.LastInsertId()
		if err != nil {
			return 0, err
		}
	} else {
		dishID = dish.ID
		_, err := tx.Exec(`UPDATE dish SET
			name = ?, category = ?, spicy_level = ?, cook_time = ?,
			kid_friendly = ?, elder_friendly = ?, description = ?, tags = ?,
			sort_order = ?, updated_at = ?
			WHERE id = ? AND deleted = 0`,
			dish.Name, dish.Category, dish.SpicyLevel, dish.CookTime,
			boolToInt(dish.KidFriendly), boolToInt(dish.ElderFriendly),
			dish.Description, dish.Tags, dish.SortOrder, now, dishID)
		if err != nil {
			return 0, err
		}
		if _, err := tx.Exec("DELETE FROM dish_ingredient WHERE dish_id = ?", dishID); err != nil {
			return 0, err
		}
	}

	for i, ing := range req.Ingredients {
		cat := "其他"
		if ing.Category != nil && strings.TrimSpace(*ing.Category) != "" {
			cat = strings.TrimSpace(*ing.Category)
		}
		_, err := tx.Exec(`INSERT INTO dish_ingredient (dish_id, name, amount, unit, category, is_optional, sort_order)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			dishID, ing.Name, ing.Amount, ing.Unit, cat, boolToInt(ing.IsOptional), i)
		if err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return dishID, nil
}

func (s *DishService) Delete(id int64) error {
	d, err := s.getByID(id)
	if err != nil {
		return err
	}
	if d == nil {
		return NewBizError(404, "菜谱不存在")
	}
	_, err = s.db.Exec("UPDATE dish SET deleted = 1, updated_at = ? WHERE id = ?",
		time.Now().Format("2006-01-02 15:04:05"), id)
	return err
}

func (s *DishService) BatchSave(reqs []model.DishSaveRequest) int {
	success := 0
	for _, r := range reqs {
		elder := true
		if r.ElderFriendly != nil {
			elder = *r.ElderFriendly
		}
		cookTime := r.CookTime
		if cookTime <= 0 {
			cookTime = 30
		}
		dish := &model.Dish{
			ID:            r.ID,
			Name:          r.Name,
			Category:      r.Category,
			SpicyLevel:    r.SpicyLevel,
			CookTime:      cookTime,
			KidFriendly:   r.KidFriendly,
			ElderFriendly: elder,
			Description:   r.Description,
			Tags:          r.Tags,
			IsActive:      true,
			SortOrder:     r.SortOrder,
		}
		if _, err := s.Save(&model.DishRequest{Dish: dish, Ingredients: r.Ingredients}); err == nil {
			success++
		}
	}
	return success
}

func (s *DishService) AllIngredientNames() ([]string, error) {
	rows, err := s.db.Query("SELECT DISTINCT name FROM dish_ingredient WHERE name IS NOT NULL AND TRIM(name) != ''")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	names := make([]string, 0)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	sort.Strings(names)
	return names, rows.Err()
}

func (s *DishService) UpdateIngredients(dishID int64, ingredients []model.DishIngredient) (int, error) {
	d, err := s.getByID(dishID)
	if err != nil {
		return 0, err
	}
	if d == nil {
		return 0, NewBizError(404, "菜谱不存在")
	}

	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec("DELETE FROM dish_ingredient WHERE dish_id = ?", dishID); err != nil {
		return 0, err
	}
	for i, ing := range ingredients {
		cat := "其他"
		if ing.Category != nil && strings.TrimSpace(*ing.Category) != "" {
			cat = strings.TrimSpace(*ing.Category)
		}
		_, err := tx.Exec(`INSERT INTO dish_ingredient (dish_id, name, amount, unit, category, is_optional, sort_order)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			dishID, ing.Name, ing.Amount, ing.Unit, cat, boolToInt(ing.IsOptional), i)
		if err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return len(ingredients), nil
}

func (s *DishService) getByID(id int64) (*model.Dish, error) {
	row := s.db.QueryRow(`SELECT id, name, category, spicy_level, cook_time, kid_friendly, elder_friendly,
		description, tags, is_active, sort_order, created_at, updated_at, deleted
		FROM dish WHERE id = ? AND deleted = 0`, id)
	d, err := scanDish(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanDish(sc scanner) (model.Dish, error) {
	var d model.Dish
	var kid, elder, active int
	var desc, tags, createdAt, updatedAt sql.NullString
	err := sc.Scan(
		&d.ID, &d.Name, &d.Category, &d.SpicyLevel, &d.CookTime,
		&kid, &elder, &desc, &tags, &active, &d.SortOrder,
		&createdAt, &updatedAt, &d.Deleted,
	)
	if err != nil {
		return d, err
	}
	d.KidFriendly = kid != 0
	d.ElderFriendly = elder != 0
	d.IsActive = active != 0
	if desc.Valid {
		d.Description = &desc.String
	}
	if tags.Valid {
		d.Tags = &tags.String
	}
	if createdAt.Valid {
		d.CreatedAt = createdAt.String
	}
	if updatedAt.Valid {
		d.UpdatedAt = updatedAt.String
	}
	return d, nil
}

func scanIngredient(sc scanner) (model.DishIngredient, error) {
	var ing model.DishIngredient
	var amount sql.NullFloat64
	var unit, category sql.NullString
	var opt int
	err := sc.Scan(&ing.ID, &ing.DishID, &ing.Name, &amount, &unit, &category, &opt, &ing.SortOrder)
	if err != nil {
		return ing, err
	}
	if amount.Valid {
		v := amount.Float64
		ing.Amount = &v
	}
	if unit.Valid {
		s := unit.String
		ing.Unit = &s
	}
	if category.Valid {
		s := category.String
		ing.Category = &s
	}
	ing.IsOptional = opt != 0
	return ing, nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func placeholders(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat("?,", n-1) + "?"
}

var _ = fmt.Sprintf

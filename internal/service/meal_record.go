package service

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"family-menu/internal/model"
)

type MealRecordService struct {
	db *sql.DB
}

func NewMealRecordService(db *sql.DB) *MealRecordService {
	return &MealRecordService{db: db}
}

func (s *MealRecordService) Save(req *model.MealRecordSaveRequest) (int64, error) {
	if req == nil || strings.TrimSpace(req.MealDate) == "" {
		return 0, NewBizError(400, "mealDate 不能为空")
	}
	if len(req.Dishes) == 0 {
		return 0, NewBizError(400, "至少需要一道菜")
	}
	mealType := strings.TrimSpace(req.MealType)
	if mealType == "" {
		mealType = "dinner"
	}

	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().Format("2006-01-02 15:04:05")
	var recordID int64
	err = tx.QueryRow(`SELECT id FROM meal_record WHERE meal_date = ? AND meal_type = ? AND deleted = 0`,
		req.MealDate, mealType).Scan(&recordID)
	if errors.Is(err, sql.ErrNoRows) {
		res, err := tx.Exec(`INSERT INTO meal_record (meal_date, meal_type, notes, created_at, updated_at, deleted)
			VALUES (?, ?, ?, ?, ?, 0)`, req.MealDate, mealType, req.Notes, now, now)
		if err != nil {
			return 0, err
		}
		recordID, err = res.LastInsertId()
		if err != nil {
			return 0, err
		}
	} else if err != nil {
		return 0, err
	} else {
		if _, err := tx.Exec(`UPDATE meal_record SET notes = ?, updated_at = ? WHERE id = ?`,
			req.Notes, now, recordID); err != nil {
			return 0, err
		}
		if _, err := tx.Exec(`DELETE FROM meal_record_dish WHERE meal_record_id = ?`, recordID); err != nil {
			return 0, err
		}
	}

	for _, item := range req.Dishes {
		if item.DishID == 0 {
			continue
		}
		role := item.Role
		if strings.TrimSpace(role) == "" {
			role = "其他"
		}
		if _, err := tx.Exec(`INSERT INTO meal_record_dish (meal_record_id, dish_id, role) VALUES (?, ?, ?)`,
			recordID, item.DishID, role); err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return recordID, nil
}

func (s *MealRecordService) GetByDate(date, mealType string) (*model.MealRecordSaveRequest, error) {
	if strings.TrimSpace(mealType) == "" {
		mealType = "dinner"
	}
	var id int64
	var mealDate, mType string
	var notes sql.NullString
	err := s.db.QueryRow(`SELECT id, meal_date, meal_type, notes FROM meal_record
		WHERE meal_date = ? AND meal_type = ? AND deleted = 0`, date, mealType).Scan(&id, &mealDate, &mType, &notes)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	rows, err := s.db.Query(`SELECT dish_id, role FROM meal_record_dish WHERE meal_record_id = ? ORDER BY id ASC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	dishes := make([]model.MealRecordDishReq, 0)
	for rows.Next() {
		var d model.MealRecordDishReq
		if err := rows.Scan(&d.DishID, &d.Role); err != nil {
			return nil, err
		}
		dishes = append(dishes, d)
	}

	vo := &model.MealRecordSaveRequest{
		MealDate: mealDate,
		MealType: mType,
		Dishes:   dishes,
	}
	if notes.Valid {
		s := notes.String
		vo.Notes = &s
	}
	return vo, rows.Err()
}

func (s *MealRecordService) ListHistory(startDate, endDate string) ([]model.MealHistoryVO, error) {
	query := `SELECT id, meal_date, meal_type, notes FROM meal_record WHERE deleted = 0`
	var args []any
	if strings.TrimSpace(startDate) != "" {
		query += " AND meal_date >= ?"
		args = append(args, strings.TrimSpace(startDate))
	}
	if strings.TrimSpace(endDate) != "" {
		query += " AND meal_date <= ?"
		args = append(args, strings.TrimSpace(endDate))
	}
	query += " ORDER BY meal_date DESC, id DESC"

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type recRow struct {
		id       int64
		date     string
		mealType string
		notes    *string
	}
	var records []recRow
	var recordIDs []any
	for rows.Next() {
		var r recRow
		var notes sql.NullString
		if err := rows.Scan(&r.id, &r.date, &r.mealType, &notes); err != nil {
			return nil, err
		}
		if notes.Valid {
			str := notes.String
			r.notes = &str
		}
		records = append(records, r)
		recordIDs = append(recordIDs, r.id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return []model.MealHistoryVO{}, nil
	}

	// 一次性查所有关联菜品
	linkRows, err := s.db.Query(`SELECT mrd.meal_record_id, d.id, d.name, d.category, d.spicy_level, d.cook_time, mrd.role
		FROM meal_record_dish mrd
		JOIN dish d ON d.id = mrd.dish_id
		WHERE mrd.meal_record_id IN (`+placeholders(len(recordIDs))+`)
		ORDER BY mrd.id ASC`, recordIDs...)
	if err != nil {
		return nil, err
	}
	defer linkRows.Close()

	dishesByRec := make(map[int64][]model.MealHistoryDish)
	for linkRows.Next() {
		var recID int64
		var item model.MealHistoryDish
		if err := linkRows.Scan(&recID, &item.ID, &item.Name, &item.Category, &item.SpicyLevel, &item.CookTime, &item.Role); err != nil {
			return nil, err
		}
		dishesByRec[recID] = append(dishesByRec[recID], item)
	}
	if err := linkRows.Err(); err != nil {
		return nil, err
	}

	result := make([]model.MealHistoryVO, 0, len(records))
	for _, r := range records {
		dishes := dishesByRec[r.id]
		if dishes == nil {
			dishes = []model.MealHistoryDish{}
		}
		result = append(result, model.MealHistoryVO{
			ID:       r.id,
			Date:     r.date,
			Weekday:  weekdayCN(r.date),
			MealType: r.mealType,
			Notes:    r.notes,
			Dishes:   dishes,
		})
	}
	return result, nil
}

func (s *MealRecordService) Delete(id int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`DELETE FROM meal_record_dish WHERE meal_record_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE meal_record SET deleted = 1, updated_at = ? WHERE id = ?`,
		time.Now().Format("2006-01-02 15:04:05"), id); err != nil {
		return err
	}
	return tx.Commit()
}

func weekdayCN(dateStr string) string {
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return ""
	}
	names := []string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
	return names[int(t.Weekday())]
}

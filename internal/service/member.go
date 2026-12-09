package service

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"family-menu/internal/model"
)

type MemberService struct {
	db *sql.DB
}

func NewMemberService(db *sql.DB) *MemberService {
	return &MemberService{db: db}
}

func (s *MemberService) ListAll() ([]model.FamilyMember, error) {
	rows, err := s.db.Query(`SELECT id, name, relation, spicy_max, notes, allergies, is_active, created_at, updated_at, deleted
		FROM family_member WHERE deleted = 0 ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]model.FamilyMember, 0)
	for rows.Next() {
		m, err := scanMember(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, m)
	}
	return list, rows.Err()
}

func (s *MemberService) Save(m *model.FamilyMember) (int64, error) {
	if m == nil || strings.TrimSpace(m.Name) == "" {
		return 0, NewBizError(400, "姓名不能为空")
	}
	if m.SpicyMax == nil || *m.SpicyMax < 0 || *m.SpicyMax > 3 {
		return 0, NewBizError(400, "辣度上限必须在 0-3 之间")
	}
	active := true
	if m.IsActive != nil {
		active = *m.IsActive
	}
	now := time.Now().Format("2006-01-02 15:04:05")

	if m.ID == 0 {
		res, err := s.db.Exec(`INSERT INTO family_member
			(name, relation, spicy_max, notes, allergies, is_active, created_at, updated_at, deleted)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, 0)`,
			m.Name, m.Relation, *m.SpicyMax, m.Notes, m.Allergies, boolToInt(active), now, now)
		if err != nil {
			return 0, err
		}
		return res.LastInsertId()
	}

	_, err := s.db.Exec(`UPDATE family_member SET
		name = ?, relation = ?, spicy_max = ?, notes = ?, allergies = ?, is_active = ?, updated_at = ?
		WHERE id = ? AND deleted = 0`,
		m.Name, m.Relation, *m.SpicyMax, m.Notes, m.Allergies, boolToInt(active), now, m.ID)
	if err != nil {
		return 0, err
	}
	return m.ID, nil
}

func (s *MemberService) Delete(id int64) error {
	_, err := s.db.Exec("UPDATE family_member SET deleted = 1, updated_at = ? WHERE id = ?",
		time.Now().Format("2006-01-02 15:04:05"), id)
	return err
}

func (s *MemberService) ToggleActive(id int64) error {
	var active int
	err := s.db.QueryRow("SELECT is_active FROM family_member WHERE id = ? AND deleted = 0", id).Scan(&active)
	if errors.Is(err, sql.ErrNoRows) {
		return NewBizError(404, "成员不存在")
	}
	if err != nil {
		return err
	}
	next := 1
	if active != 0 {
		next = 0
	}
	_, err = s.db.Exec("UPDATE family_member SET is_active = ?, updated_at = ? WHERE id = ?",
		next, time.Now().Format("2006-01-02 15:04:05"), id)
	return err
}

func scanMember(sc scanner) (model.FamilyMember, error) {
	var m model.FamilyMember
	var relation, notes, allergies, createdAt, updatedAt sql.NullString
	var spicyMax sql.NullInt64
	var active int
	err := sc.Scan(&m.ID, &m.Name, &relation, &spicyMax, &notes, &allergies, &active, &createdAt, &updatedAt, &m.Deleted)
	if err != nil {
		return m, err
	}
	if relation.Valid {
		s := relation.String
		m.Relation = &s
	}
	if spicyMax.Valid {
		v := int(spicyMax.Int64)
		m.SpicyMax = &v
	}
	if notes.Valid {
		s := notes.String
		m.Notes = &s
	}
	if allergies.Valid {
		s := allergies.String
		m.Allergies = &s
	}
	b := active != 0
	m.IsActive = &b
	if createdAt.Valid {
		m.CreatedAt = createdAt.String
	}
	if updatedAt.Valid {
		m.UpdatedAt = updatedAt.String
	}
	return m, nil
}

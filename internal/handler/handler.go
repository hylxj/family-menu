package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"family-menu/internal/model"
	"family-menu/internal/service"
)

type Handler struct {
	dishSvc   *service.DishService
	memberSvc *service.MemberService
	recordSvc *service.MealRecordService
	menuSvc   *service.MenuService
}

func New(dishSvc *service.DishService, memberSvc *service.MemberService, recordSvc *service.MealRecordService, menuSvc *service.MenuService) *Handler {
	return &Handler{
		dishSvc:   dishSvc,
		memberSvc: memberSvc,
		recordSvc: recordSvc,
		menuSvc:   menuSvc,
	}
}

func (h *Handler) Register(mux *http.ServeMux) {
	// 健康检查
	mux.HandleFunc("GET /api/health", h.health)

	// 菜谱
	mux.HandleFunc("GET /api/dishes", h.listDishes)
	mux.HandleFunc("GET /api/dishes/ingredients", h.allIngredients)
	mux.HandleFunc("POST /api/dishes/batch", h.batchDishes)
	mux.HandleFunc("GET /api/dishes/{id}", h.getDishDetail)
	mux.HandleFunc("POST /api/dishes", h.saveDish)
	mux.HandleFunc("PUT /api/dishes/{id}", h.updateDish)
	mux.HandleFunc("DELETE /api/dishes/{id}", h.deleteDish)
	mux.HandleFunc("PUT /api/dishes/{id}/ingredients", h.updateDishIngredients)

	// 家庭成员
	mux.HandleFunc("GET /api/members", h.listMembers)
	mux.HandleFunc("POST /api/members", h.saveMember)
	mux.HandleFunc("PUT /api/members/{id}", h.updateMember)
	mux.HandleFunc("DELETE /api/members/{id}", h.deleteMember)
	mux.HandleFunc("POST /api/members/{id}/toggle", h.toggleMember)

	// 用餐记录
	mux.HandleFunc("POST /api/meal-records", h.saveMealRecord)
	mux.HandleFunc("GET /api/meal-records", h.getMealRecord)
	mux.HandleFunc("GET /api/meal-records/history", h.listMealHistory)
	mux.HandleFunc("DELETE /api/meal-records/{id}", h.deleteMealRecord)

	// 菜单生成 & 换菜
	mux.HandleFunc("POST /api/menu/generate", h.generateMenu)
	mux.HandleFunc("GET /api/menu/generate", h.generateMenu)
	mux.HandleFunc("POST /api/menu/swap", h.swapDish)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	writeOK(w, map[string]any{
		"status":    "UP",
		"service":   "family-menu-lite",
		"timestamp": time.Now().Format("2006-01-02 15:04:05"),
	})
}

func (h *Handler) listDishes(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	list, err := h.dishSvc.List(q.Get("category"), q.Get("keyword"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, list)
}

func (h *Handler) getDishDetail(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeFail(w, 400, "无效的ID")
		return
	}
	vo, err := h.dishSvc.GetDetail(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, vo)
}

func (h *Handler) saveDish(w http.ResponseWriter, r *http.Request) {
	var req model.DishRequest
	if err := decodeJSON(r, &req); err != nil {
		writeFail(w, 400, "请求体格式错误")
		return
	}
	id, err := h.dishSvc.Save(&req)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, id)
}

func (h *Handler) updateDish(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeFail(w, 400, "无效的ID")
		return
	}
	var req model.DishRequest
	if err := decodeJSON(r, &req); err != nil {
		writeFail(w, 400, "请求体格式错误")
		return
	}
	if req.Dish != nil {
		req.Dish.ID = id
	}
	savedID, err := h.dishSvc.Save(&req)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, savedID)
}

func (h *Handler) deleteDish(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeFail(w, 400, "无效的ID")
		return
	}
	if err := h.dishSvc.Delete(id); err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, nil)
}

func (h *Handler) batchDishes(w http.ResponseWriter, r *http.Request) {
	var reqs []model.DishSaveRequest
	if err := decodeJSON(r, &reqs); err != nil {
		writeFail(w, 400, "请求体格式错误")
		return
	}
	writeOK(w, h.dishSvc.BatchSave(reqs))
}

func (h *Handler) allIngredients(w http.ResponseWriter, r *http.Request) {
	names, err := h.dishSvc.AllIngredientNames()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, names)
}

func (h *Handler) updateDishIngredients(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeFail(w, 400, "无效的ID")
		return
	}
	var ings []model.DishIngredient
	if err := decodeJSON(r, &ings); err != nil {
		writeFail(w, 400, "请求体格式错误")
		return
	}
	cnt, err := h.dishSvc.UpdateIngredients(id, ings)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, cnt)
}

func (h *Handler) listMembers(w http.ResponseWriter, r *http.Request) {
	list, err := h.memberSvc.ListAll()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, list)
}

func (h *Handler) saveMember(w http.ResponseWriter, r *http.Request) {
	var m model.FamilyMember
	if err := decodeJSON(r, &m); err != nil {
		writeFail(w, 400, "请求体格式错误")
		return
	}
	id, err := h.memberSvc.Save(&m)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, id)
}

func (h *Handler) updateMember(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeFail(w, 400, "无效的ID")
		return
	}
	var m model.FamilyMember
	if err := decodeJSON(r, &m); err != nil {
		writeFail(w, 400, "请求体格式错误")
		return
	}
	m.ID = id
	savedID, err := h.memberSvc.Save(&m)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, savedID)
}

func (h *Handler) deleteMember(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeFail(w, 400, "无效的ID")
		return
	}
	if err := h.memberSvc.Delete(id); err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, nil)
}

func (h *Handler) toggleMember(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeFail(w, 400, "无效的ID")
		return
	}
	if err := h.memberSvc.ToggleActive(id); err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, nil)
}

func (h *Handler) saveMealRecord(w http.ResponseWriter, r *http.Request) {
	var req model.MealRecordSaveRequest
	if err := decodeJSON(r, &req); err != nil {
		writeFail(w, 400, "请求体格式错误")
		return
	}
	id, err := h.recordSvc.Save(&req)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, id)
}

func (h *Handler) getMealRecord(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	date := q.Get("date")
	if date == "" {
		writeFail(w, 400, "date 不能为空")
		return
	}
	mealType := q.Get("mealType")
	if mealType == "" {
		mealType = "dinner"
	}
	vo, err := h.recordSvc.GetByDate(date, mealType)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, vo)
}

func (h *Handler) listMealHistory(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	list, err := h.recordSvc.ListHistory(q.Get("startDate"), q.Get("endDate"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, list)
}

func (h *Handler) deleteMealRecord(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeFail(w, 400, "无效的ID")
		return
	}
	if err := h.recordSvc.Delete(id); err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, nil)
}

func (h *Handler) generateMenu(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	startDate := time.Now()
	if s := q.Get("startDate"); s != "" {
		if t, err := time.Parse("2006-01-02", s); err == nil {
			startDate = t
		}
	}
	days := parseIntDefault(q.Get("days"), 7)
	historyDays := parseIntDefault(q.Get("historyDays"), 14)

	vo, err := h.menuSvc.GenerateWeekMenu(startDate, days, historyDays)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, vo)
}

func (h *Handler) swapDish(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	category := q.Get("category")
	if category == "" {
		writeFail(w, 400, "category 不能为空")
		return
	}
	spicyLevel := parseIntDefault(q.Get("spicyLevel"), 3)

	var exclude []int64
	if r.Body != nil {
		body, _ := io.ReadAll(r.Body)
		if len(body) > 0 {
			_ = json.Unmarshal(body, &exclude)
		}
	}

	dish, err := h.menuSvc.SwapDish(category, exclude, spicyLevel)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, dish)
}

// ===== 工具函数 =====

func parseID(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}

func parseIntDefault(s string, def int) int {
	if s == "" {
		return def
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return v
}

func decodeJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}

func writeOK(w http.ResponseWriter, data any) {
	writeJSON(w, http.StatusOK, model.Result{
		Code:      200,
		Message:   "操作成功",
		Data:      data,
		Timestamp: time.Now().UnixMilli(),
	})
}

func writeFail(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, http.StatusOK, model.Result{
		Code:      code,
		Message:   msg,
		Timestamp: time.Now().UnixMilli(),
	})
}

func writeErr(w http.ResponseWriter, err error) {
	var biz *service.BizError
	if errors.As(err, &biz) {
		writeFail(w, biz.Code, biz.Message)
		return
	}
	writeFail(w, 500, err.Error())
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

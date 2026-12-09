package model

// Result 统一返回结构（与原 Java Result 100% 兼容）
type Result struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	Data      any    `json:"data,omitempty"`
	Timestamp int64  `json:"timestamp"`
}

// Dish 菜谱
type Dish struct {
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	Category      string  `json:"category"`
	SpicyLevel    int     `json:"spicyLevel"`
	CookTime      int     `json:"cookTime"`
	KidFriendly   bool    `json:"kidFriendly"`
	ElderFriendly bool    `json:"elderFriendly"`
	Description   *string `json:"description,omitempty"`
	Tags          *string `json:"tags,omitempty"`
	IsActive      bool    `json:"isActive"`
	SortOrder     int     `json:"sortOrder"`
	CreatedAt     string  `json:"createdAt,omitempty"`
	UpdatedAt     string  `json:"updatedAt,omitempty"`
	Deleted       int     `json:"deleted"`
}

// DishIngredient 食材
type DishIngredient struct {
	ID         int64    `json:"id,omitempty"`
	DishID     int64    `json:"dishId,omitempty"`
	Name       string   `json:"name"`
	Amount     *float64 `json:"amount,omitempty"`
	Unit       *string  `json:"unit,omitempty"`
	Category   *string  `json:"category,omitempty"`
	IsOptional bool     `json:"isOptional"`
	SortOrder  int      `json:"sortOrder"`
}

// DishDetailVO 菜谱详情
type DishDetailVO struct {
	Dish        *Dish            `json:"dish"`
	Ingredients []DishIngredient `json:"ingredients"`
}

// DishRequest 新增/编辑菜谱请求体
type DishRequest struct {
	Dish        *Dish            `json:"dish"`
	Ingredients []DishIngredient `json:"ingredients"`
}

// DishSaveRequest 批量导入菜谱请求体
type DishSaveRequest struct {
	ID            int64            `json:"id,omitempty"`
	Name          string           `json:"name"`
	Category      string           `json:"category"`
	SpicyLevel    int              `json:"spicyLevel"`
	CookTime      int              `json:"cookTime"`
	KidFriendly   bool             `json:"kidFriendly"`
	ElderFriendly *bool            `json:"elderFriendly,omitempty"`
	Description   *string          `json:"description,omitempty"`
	Tags          *string          `json:"tags,omitempty"`
	SortOrder     int              `json:"sortOrder"`
	Ingredients   []DishIngredient `json:"ingredients"`
}

// FamilyMember 家庭成员
type FamilyMember struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	Relation  *string `json:"relation,omitempty"`
	SpicyMax  *int    `json:"spicyMax"`
	Notes     *string `json:"notes,omitempty"`
	Allergies *string `json:"allergies,omitempty"`
	IsActive  *bool   `json:"isActive"`
	CreatedAt string  `json:"createdAt,omitempty"`
	UpdatedAt string  `json:"updatedAt,omitempty"`
	Deleted   int     `json:"deleted"`
}

// MealRecordSaveRequest 保存/查询某天菜单请求与响应
type MealRecordSaveRequest struct {
	MealDate string              `json:"mealDate"`
	MealType string              `json:"mealType"`
	Notes    *string             `json:"notes,omitempty"`
	Dishes   []MealRecordDishReq `json:"dishes"`
}

type MealRecordDishReq struct {
	DishID int64  `json:"dishId"`
	Role   string `json:"role"`
}

// MealHistoryVO 历史菜单记录
type MealHistoryVO struct {
	ID       int64             `json:"id"`
	Date     string            `json:"date"`
	Weekday  string            `json:"weekday"`
	MealType string            `json:"mealType"`
	Notes    *string           `json:"notes,omitempty"`
	Dishes   []MealHistoryDish `json:"dishes"`
}

type MealHistoryDish struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	SpicyLevel int    `json:"spicyLevel"`
	CookTime   int    `json:"cookTime"`
	Role       string `json:"role"`
}

// WeekMenuVO 生成的周菜单
type WeekMenuVO struct {
	StartDate    string          `json:"startDate"`
	EndDate      string          `json:"endDate"`
	DayMenus     []DayMenu       `json:"dayMenus"`
	ShoppingList *ShoppingListVO `json:"shoppingList"`
}

type DayMenu struct {
	Date      string  `json:"date"`
	Weekday   string  `json:"weekday"`
	MainDish  *Dish   `json:"mainDish,omitempty"`
	SideDish  *Dish   `json:"sideDish,omitempty"`
	SoupDish  *Dish   `json:"soupDish,omitempty"`
	ColdDish  *Dish   `json:"coldDish,omitempty"`
	AllDishes []*Dish `json:"allDishes"`
}

// ShoppingListVO 购物清单
type ShoppingListVO struct {
	StartDate  string            `json:"startDate"`
	EndDate    string            `json:"endDate"`
	Groups     []IngredientGroup `json:"groups"`
	TotalCount int               `json:"totalCount"`
}

type IngredientGroup struct {
	Category string             `json:"category"`
	Icon     string             `json:"icon"`
	Items    []ShoppingListItem `json:"items"`
}

type ShoppingListItem struct {
	Name   string  `json:"name"`
	Amount float64 `json:"amount"`
	Unit   string  `json:"unit,omitempty"`
	UsedIn string  `json:"usedIn,omitempty"`
}

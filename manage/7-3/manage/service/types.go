package service

type LoginPasswordRequest struct {
	UserName string `json:"userName"`
	Password string `json:"password"`
}

type LoginPasswordReply struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refreshToken"`
}

type GetUserListRequest struct {
	*QueryRequest
}

type QueryRequest struct {
	Page    int    `json:"pageIndex" form:"pageIndex"`
	Size    int    `json:"pageSize" form:"pageSize"`
	Keyword string `json:"keyword" form:"keyword"`
}

type GetUserListReply struct {
	ID        uint   `json:"id"`
	Username  string `json:"username"`
	Avatar    string `json:"avatar"`
	Phone     string `json:"phone"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type AddUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Phone    string `json:"phone"`
	Email    string `json:"email"`
	Remarks  string `json:"remarks"`
	RoleId   uint   `json:"roleId"`
}

type GetUserDetailReply struct {
	ID uint `json:"id"`
	AddUserRequest
}

type UpdateUserRequest struct {
	ID uint `json:"id"`
	AddUserRequest
}

type GetRoleListRequest struct {
	*QueryRequest
}

type GetRoleListReply struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	Sort      int    `json:"sort"`
	IsAdmin   int    `json:"is_admin"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type AddRoleRequest struct {
	Name    string `json:"name"`
	Sort    int64  `json:"sort"`
	IsAdmin int8   `json:"isAdmin"`
	Remarks string `json:"remarks"`
	MenuId  []uint `json:"menuId"`
}

type GetRoleDetailReply struct {
	ID uint `json:"id"`
	AddRoleRequest
}

type UpdateRoleRequest struct {
	ID uint `json:"id"`
	AddRoleRequest
}

type AllRoleListReply struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type MenuReply struct {
	ID            uint         `json:"id"`
	ParentId      uint         `json:"parent_id"`
	Name          string       `json:"name"`
	WebIcon       string       `json:"web_icon"`
	Sort          int          `json:"sort"`
	Path          string       `json:"path"`
	Level         int          `json:"level"`
	ComponentName string       `json:"component_name"`
	SubMenus      []*MenuReply `json:"sub_menus"`
}

type AllMenu struct {
	ID            uint   `json:"id"`
	ParentId      uint   `json:"parent_id"`
	Name          string `json:"name"`
	WebIcon       string `json:"web_icon"`
	Sort          int    `json:"sort"`
	Path          string `json:"path"`
	Level         int    `json:"level"`
	ComponentName string `json:"component_name"`
}

type AddMenuRequest struct {
	ParentId      uint   `json:"parent_id"`
	Name          string `json:"name"`
	WebIcon       string `json:"web_icon"`
	Path          string `json:"path"`
	Sort          int    `json:"sort"`
	Level         int    `json:"level"`
	ComponentName string `json:"component_name"`
}

type UpdateMenuRequest struct {
	ID uint `json:"id"`
	AddMenuRequest
}

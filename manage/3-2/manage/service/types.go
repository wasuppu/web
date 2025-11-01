package service

type LoginPasswordRequest struct {
	UserName string `json:"userName"`
	Password string `json:"password"`
}

type LoginPasswordReply struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refreshToken"`
}

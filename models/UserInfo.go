package models

type UserInfo struct {
	UserName string `form:"username" json:"username"`
	Pwd      string `form:"pwd" json:"pwd"`
}

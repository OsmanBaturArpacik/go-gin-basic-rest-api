package model

type SearchProcessQuery struct {
	Query string `form:"q" binding:"required,kql"`
}

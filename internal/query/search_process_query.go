package query

type SearchProcessQuery struct {
	KQL string `form:"q" binding:"required,kql"`
}

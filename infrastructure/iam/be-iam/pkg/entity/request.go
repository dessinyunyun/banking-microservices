package entity

type IDParam struct {
	ID string `uri:"id" validate:"required,uuid"`
}

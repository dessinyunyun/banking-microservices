package presenter

import "github.com/dessinyunyun/iam/pkg/entity"

type PermissionResp struct {
	ResponseFields
	Name        string `json:"name"`
	Module      string `json:"module"`
	Description string `json:"description"`
}

func (r *PermissionResp) DtoToResp(dto *entity.PermissionDto) *PermissionResp {

	r.ResponseFields = responseFields(dto.Fields)

	r.Name = dto.Name
	r.Module = dto.Module
	r.Description = dto.Description
	return r
}

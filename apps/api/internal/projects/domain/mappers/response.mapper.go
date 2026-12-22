package projects

import (
	commonMappers "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/mappers"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto"
	output "github.com/ErickLabrada/PodLoom/apps/api/internal/projects/domain/dto/output"
)

func ToPersonData(p dtos.PersonDto) output.PersonData {
	return output.PersonData{
		ID:                p.ID,
		Username:          p.Username,
		Names:             p.Names,
		LastNames:         p.LastNames,
		ProfilePictureUrl: p.ProfilePictureUrl,
		CanManage:         p.CanManage,
	}
}

func toPeopleData(people []dtos.PersonDto) []output.PersonData {
	data := make([]output.PersonData, len(people))
	for i, p := range people {
		data[i] = ToPersonData(p)
	}
	return data
}

func ToProjectData(p dtos.ProjectDto) output.ProjectData {
	documents := make([]output.DocumentData, len(p.Documents))
	for i, d := range p.Documents {
		documents[i] = output.DocumentData{ID: d.ID, Title: d.Title, Url: d.Url, IsFile: d.StorageKey != "", Size: d.Size, CreatedAt: d.CreatedAt}
	}
	return output.ProjectData{
		ID:          p.ID,
		Title:       p.Title,
		Description: p.Description,
		Manager:     ToPersonData(p.Manager),
		Members:     toPeopleData(p.Members),
		Documents:   documents,
		CanEdit:     p.CanEdit,
		CanAdmin:    p.CanAdmin,
		CreatedAt:   p.CreatedAt,
	}
}

func ToListProjectsResponse(success bool, msg string, projects []dtos.ProjectDto) output.ListProjectsResponse {
	data := make([]output.ProjectData, len(projects))
	for i, p := range projects {
		data[i] = ToProjectData(p)
	}
	return output.ListProjectsResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: data}
}

func ToGetProjectResponse(success bool, msg string, project dtos.ProjectDto) output.GetProjectResponse {
	return output.GetProjectResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToProjectData(project)}
}

func ToCreateProjectResponse(success bool, msg string, project dtos.ProjectDto) output.CreateProjectResponse {
	return output.CreateProjectResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToProjectData(project)}
}

func ToUpdateProjectResponse(success bool, msg string, project dtos.ProjectDto) output.UpdateProjectResponse {
	return output.UpdateProjectResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToProjectData(project)}
}

func ToDeleteProjectResponse(success bool, msg string) output.DeleteProjectResponse {
	return output.DeleteProjectResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg)}
}

func ToSetProjectMembersResponse(success bool, msg string, project dtos.ProjectDto) output.SetProjectMembersResponse {
	return output.SetProjectMembersResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToProjectData(project)}
}

func ToSetProjectManagerResponse(success bool, msg string, project dtos.ProjectDto) output.SetProjectManagerResponse {
	return output.SetProjectManagerResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToProjectData(project)}
}

func ToListPeopleResponse(success bool, msg string, people []dtos.PersonDto) output.ListPeopleResponse {
	return output.ListPeopleResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: toPeopleData(people)}
}

func ToAddDocumentLinkResponse(success bool, msg string, project dtos.ProjectDto) output.AddDocumentLinkResponse {
	return output.AddDocumentLinkResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToProjectData(project)}
}

func ToUploadDocumentResponse(success bool, msg string, project dtos.ProjectDto) output.UploadDocumentResponse {
	return output.UploadDocumentResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToProjectData(project)}
}

func ToDeleteDocumentResponse(success bool, msg string, project dtos.ProjectDto) output.DeleteDocumentResponse {
	return output.DeleteDocumentResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToProjectData(project)}
}

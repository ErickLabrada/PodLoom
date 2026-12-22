package reviews

import (
	commonMappers "github.com/ErickLabrada/PodLoom/apps/api/internal/common/domain/mappers"
	dtos "github.com/ErickLabrada/PodLoom/apps/api/internal/reviews/domain/dto"
	output "github.com/ErickLabrada/PodLoom/apps/api/internal/reviews/domain/dto/output"
)

func toPersonData(p dtos.PersonDto) output.PersonData {
	return output.PersonData{ID: p.ID, Username: p.Username, Names: p.Names, LastNames: p.LastNames, ProfilePictureUrl: p.ProfilePictureUrl}
}

func toSections(questions []dtos.QuestionDto) []output.SectionData {
	sections := []output.SectionData{}
	for _, q := range questions {
		if len(sections) == 0 || sections[len(sections)-1].Title != q.Section {
			sections = append(sections, output.SectionData{Title: q.Section})
		}
		s := &sections[len(sections)-1]
		s.Questions = append(s.Questions, output.QuestionData{ID: q.ID, Text: q.Text, Answer: q.Answer, Feedback: q.Feedback})
	}
	return sections
}

func ToReviewData(r dtos.ReviewDto) output.ReviewData {
	return output.ReviewData{
		ID:            r.ID,
		ProjectID:     r.ProjectID,
		ProjectTitle:  r.ProjectTitle,
		Card:          output.CardRefData{ID: r.Card.ID, PublicID: r.Card.PublicID, Title: r.Card.Title, Column: r.Card.Column},
		Reviewer:      toPersonData(r.Reviewer),
		RequestedBy:   toPersonData(r.RequestedBy),
		Status:        r.Status,
		Result:        r.Result,
		QuestionCount: r.QuestionCount,
		AnsweredCount: r.AnsweredCount,
		CreatedAt:     r.CreatedAt,
		CompletedAt:   r.CompletedAt,
	}
}

func ToReviewDetailData(r dtos.ReviewDto) output.ReviewDetailData {
	return output.ReviewDetailData{ReviewData: ToReviewData(r), Feedback: r.Feedback, Sections: toSections(r.Questions), CanReview: r.CanReview}
}

func ToListReviewsResponse(success bool, msg string, reviews []dtos.ReviewDto) output.ListReviewsResponse {
	data := make([]output.ReviewData, len(reviews))
	for i, r := range reviews {
		data[i] = ToReviewData(r)
	}
	return output.ListReviewsResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: data}
}

func ToRequestReviewResponse(success bool, msg string, review dtos.ReviewDto) output.RequestReviewResponse {
	return output.RequestReviewResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToReviewDetailData(review)}
}

func ToGetReviewResponse(success bool, msg string, review dtos.ReviewDto) output.GetReviewResponse {
	return output.GetReviewResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToReviewDetailData(review)}
}

func ToAnswerQuestionResponse(success bool, msg string, review dtos.ReviewDto) output.AnswerQuestionResponse {
	return output.AnswerQuestionResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToReviewDetailData(review)}
}

func ToFinishReviewResponse(success bool, msg string, review dtos.ReviewDto) output.FinishReviewResponse {
	return output.FinishReviewResponse{BaseResponse: commonMappers.ToBaseResponse(success, msg), Data: ToReviewDetailData(review)}
}

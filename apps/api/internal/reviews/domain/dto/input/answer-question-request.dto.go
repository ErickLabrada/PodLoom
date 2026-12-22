package reviews

type AnswerQuestionRequest struct {
	ActorID  string
	ReviewID string
	ID       string
	Answer   string
	Feedback string
}

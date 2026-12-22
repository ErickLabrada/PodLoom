package reviews

// In the order they are asked; a section's questions are together. Answer is
// "" until it is answered.
type QuestionDto struct {
	ID       string
	Section  string
	Text     string
	Answer   string
	Feedback string
}

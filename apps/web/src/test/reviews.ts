import type { Review } from '../api/reviews'
import { person } from './cards'

export const makeReview = (over: Partial<Review> = {}): Review => ({
  id: 'r1',
  projectId: 'p1',
  projectTitle: 'Apollo',
  card: { id: 'c1', publicId: 'WEB-1', title: 'Login', column: 'in_process' },
  reviewer: person('dev'),
  requestedBy: person('pm'),
  status: 'pending',
  result: '',
  questionCount: 3,
  answeredCount: 0,
  createdAt: '2026-12-21T10:00:00Z',
  completedAt: '',
  feedback: '',
  sections: [
    {
      title: 'Requirements',
      questions: [
        { id: 'q1', text: 'It does what the card asks.', answer: '', feedback: '' },
        { id: 'q2', text: 'Edge cases are handled.', answer: '', feedback: '' },
      ],
    },
    { title: 'Tests', questions: [{ id: 'q3', text: 'All tests pass.', answer: '', feedback: '' }] },
  ],
  canReview: true,
  ...over,
})

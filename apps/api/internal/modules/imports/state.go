package imports

// Transition returns the review state a pending line moves to on action. Only a
// pending line can be reviewed: an accepted, matched or skipped line is final, so
// a skipped line cannot be accepted later without a new batch.
func Transition(from ReviewState, action ReviewAction) (ReviewState, error) {
	switch action {
	case ActionAcceptAsDraft, ActionMatch, ActionSkip:
	default:
		return "", ErrInvalidAction
	}
	if from != ReviewPending {
		return "", ErrLineAlreadyReviewed
	}
	switch action {
	case ActionAcceptAsDraft:
		return ReviewAcceptedAsDraft, nil
	case ActionMatch:
		return ReviewMatched, nil
	default:
		return ReviewSkipped, nil
	}
}

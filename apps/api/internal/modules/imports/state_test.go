package imports

import (
	"errors"
	"testing"
)

// TestReviewTransitionTable covers every (state, action) pair. Only pending lines
// move; every other state refuses every action.
func TestReviewTransitionTable(t *testing.T) {
	states := []ReviewState{ReviewPending, ReviewAcceptedAsDraft, ReviewMatched, ReviewSkipped}
	actions := []ReviewAction{ActionAcceptAsDraft, ActionMatch, ActionSkip}
	want := map[ReviewState]map[ReviewAction]ReviewState{
		ReviewPending: {
			ActionAcceptAsDraft: ReviewAcceptedAsDraft,
			ActionMatch:         ReviewMatched,
			ActionSkip:          ReviewSkipped,
		},
	}
	for _, from := range states {
		for _, action := range actions {
			got, err := Transition(from, action)
			if from != ReviewPending {
				if !errors.Is(err, ErrLineAlreadyReviewed) {
					t.Fatalf("Transition(%s, %s) err = %v, want ErrLineAlreadyReviewed", from, action, err)
				}
				if got != "" {
					t.Fatalf("Transition(%s, %s) state = %q, want empty", from, action, got)
				}
				continue
			}
			if err != nil {
				t.Fatalf("Transition(%s, %s) unexpected err %v", from, action, err)
			}
			if got != want[from][action] {
				t.Fatalf("Transition(%s, %s) = %s, want %s", from, action, got, want[from][action])
			}
		}
	}
}

// TestSkippedLineCannotBeAccepted is the acceptance case: a skipped line stays
// skipped and refuses an accept.
func TestSkippedLineCannotBeAccepted(t *testing.T) {
	skipped, err := Transition(ReviewPending, ActionSkip)
	if err != nil || skipped != ReviewSkipped {
		t.Fatalf("skip = %q, %v", skipped, err)
	}
	if _, err := Transition(skipped, ActionAcceptAsDraft); !errors.Is(err, ErrLineAlreadyReviewed) {
		t.Fatalf("accept after skip err = %v, want ErrLineAlreadyReviewed", err)
	}
}

func TestUnknownActionRejected(t *testing.T) {
	if _, err := Transition(ReviewPending, ReviewAction("post")); !errors.Is(err, ErrInvalidAction) {
		t.Fatalf("unknown action err = %v, want ErrInvalidAction", err)
	}
}

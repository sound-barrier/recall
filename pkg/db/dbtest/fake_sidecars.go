package dbtest

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"recall/pkg/db"
	"recall/pkg/parser"
)

func (f *Fake) SetAnnotation(a db.Annotation) error { return f.setAnnotation(a, "") }

// SetAnnotationAt mirrors SQLStore's restore path: the row keeps the instant
// it carries, and an empty one falls back to the Fake's clock.
func (f *Fake) SetAnnotationAt(a db.Annotation) error { return f.setAnnotation(a, a.AnnotatedAt) }

func (f *Fake) setAnnotation(a db.Annotation, annotatedAt string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Annotations == nil {
		f.Annotations = map[string]db.Annotation{}
	}
	a.AnnotatedAt = suppliedInstantOrNow(annotatedAt)
	f.Annotations[a.MatchKey] = a
	return nil
}

func (f *Fake) DeleteAnnotation(matchKey string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.Annotations, matchKey)
	return nil
}

func (f *Fake) LoadAnnotations() (map[string]db.Annotation, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make(map[string]db.Annotation, len(f.Annotations))
	maps.Copy(out, f.Annotations)
	return out, nil
}

func (f *Fake) HideMatch(matchKey string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.HideCalls = append(f.HideCalls, matchKey)
	if f.Hidden == nil {
		f.Hidden = map[string]bool{}
	}
	f.Hidden[matchKey] = true
	return nil
}

func (f *Fake) UnhideMatch(matchKey string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.UnhideCalls = append(f.UnhideCalls, matchKey)
	delete(f.Hidden, matchKey)
	return nil
}

func (f *Fake) SetReview(matchKey, reviewedBy string) error {
	return f.SetReviewAt(matchKey, reviewedBy, "")
}

// SetReviewAt mirrors SQLStore's restore path: a supplied instant is written
// as given, an empty one falls back to the Fake's clock.
func (f *Fake) SetReviewAt(matchKey, reviewedBy, reviewedAt string) error {
	// the baseline migration pins the vocabulary with a CHECK constraint, so SQLStore
	// rejects anything else. Mirror it: a Fake that accepts a reviewer the
	// real store refuses lets every test built on it reach a state
	// production cannot, and makes the defensive code written for that
	// state look live.
	if reviewedBy != "self" && reviewedBy != "coach" {
		return fmt.Errorf("dbtest: reviewed_by %q violates the self/coach vocabulary", reviewedBy)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Reviews == nil {
		f.Reviews = map[string]db.ReviewState{}
	}
	// Exactly SQLStore's rule: a supplied instant is written as given (the
	// restore path), an empty one is stamped now — including over a stamp
	// already there, because re-marking a match reviewed is a live edit.
	// This deliberately does NOT preserve a previously-seeded value: a Fake
	// that froze reviewed_at let tests reach a state the real store cannot
	// produce. Seed a specific instant with SetReviewAt.
	prev := f.Reviews[matchKey]
	if reviewedAt != "" {
		prev.ReviewedAt = reviewedAt
	} else {
		prev.ReviewedAt = nowRFC3339()
	}
	prev.ReviewedBy = reviewedBy
	f.Reviews[matchKey] = prev
	return nil
}

func (f *Fake) ClearReview(matchKey string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.Reviews, matchKey)
	return nil
}

func (f *Fake) LoadReviews() (map[string]db.ReviewState, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make(map[string]db.ReviewState, len(f.Reviews))
	maps.Copy(out, f.Reviews)
	return out, nil
}

func (f *Fake) SetMatchQueue(matchKey, queueType string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Queues == nil {
		f.Queues = map[string]db.QueueState{}
	}
	prev := f.Queues[matchKey]
	if prev.OverriddenAt == "" {
		prev.OverriddenAt = time.Now().UTC().Format(time.RFC3339)
	}
	prev.QueueType = queueType
	f.Queues[matchKey] = prev
	return nil
}

func (f *Fake) ClearMatchQueue(matchKey string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.Queues, matchKey)
	return nil
}

func (f *Fake) BulkSetMatchQueue(matchKeys []string, queueType string) error {
	for _, k := range matchKeys {
		if queueType == "" {
			if err := f.ClearMatchQueue(k); err != nil {
				return err
			}
			continue
		}
		if err := f.SetMatchQueue(k, queueType); err != nil {
			return err
		}
	}
	return nil
}

func (f *Fake) LoadMatchQueues() (map[string]db.QueueState, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make(map[string]db.QueueState, len(f.Queues))
	maps.Copy(out, f.Queues)
	return out, nil
}

func (f *Fake) SetMatchPlayMode(matchKey, playMode string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.PlayModes == nil {
		f.PlayModes = map[string]db.PlayModeState{}
	}
	prev := f.PlayModes[matchKey]
	if prev.OverriddenAt == "" {
		prev.OverriddenAt = time.Now().UTC().Format(time.RFC3339)
	}
	prev.PlayMode = playMode
	f.PlayModes[matchKey] = prev
	return nil
}

func (f *Fake) ClearMatchPlayMode(matchKey string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.PlayModes, matchKey)
	return nil
}

func (f *Fake) BulkSetMatchPlayMode(matchKeys []string, playMode string) error {
	for _, k := range matchKeys {
		if playMode == "" {
			if err := f.ClearMatchPlayMode(k); err != nil {
				return err
			}
			continue
		}
		if err := f.SetMatchPlayMode(k, playMode); err != nil {
			return err
		}
	}
	return nil
}

func (f *Fake) LoadMatchPlayModes() (map[string]db.PlayModeState, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make(map[string]db.PlayModeState, len(f.PlayModes))
	maps.Copy(out, f.PlayModes)
	return out, nil
}

func (f *Fake) PinMatch(matchKey string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Pinned == nil {
		f.Pinned = map[string]bool{}
	}
	f.Pinned[matchKey] = true
	return nil
}

func (f *Fake) UnpinMatch(matchKey string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.Pinned, matchKey)
	return nil
}

func (f *Fake) LoadPinnedKeys() (map[string]bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make(map[string]bool, len(f.Pinned))
	maps.Copy(out, f.Pinned)
	return out, nil
}

func (f *Fake) LoadHiddenKeys() (map[string]bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make(map[string]bool, len(f.Hidden))
	maps.Copy(out, f.Hidden)
	return out, nil
}

// Reference-gap acknowledgements — mirrors SQLStore's presence-is-state
// sidecar; both writes idempotent.

func (f *Fake) AcknowledgeReferenceGap(matchKey string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.AckedReferenceGaps == nil {
		f.AckedReferenceGaps = map[string]bool{}
	}
	f.AckedReferenceGaps[matchKey] = true
	return nil
}

func (f *Fake) UnacknowledgeReferenceGap(matchKey string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.AckedReferenceGaps, matchKey)
	return nil
}

func (f *Fake) LoadAcknowledgedReferenceGaps() (map[string]bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make(map[string]bool, len(f.AckedReferenceGaps))
	maps.Copy(out, f.AckedReferenceGaps)
	return out, nil
}

// Field-reading confirmations — mirrors SQLStore's: the value is replaced on a
// second confirm, removal is idempotent, and a field outside the data
// vocabulary is refused as the column's CHECK refuses it.

var errConfirmationNotDataPath = errors.New("field confirmation names no data path")

func (f *Fake) ConfirmFieldReading(matchKey string, field parser.FieldPath, value string) error {
	if !strings.HasPrefix(string(field), "data.") {
		return errConfirmationNotDataPath
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.ConfirmedReadings == nil {
		f.ConfirmedReadings = map[string]db.ConfirmedReadings{}
	}
	if f.ConfirmedReadings[matchKey] == nil {
		f.ConfirmedReadings[matchKey] = db.ConfirmedReadings{}
	}
	f.ConfirmedReadings[matchKey][field] = value
	return nil
}

func (f *Fake) UnconfirmFieldReading(matchKey string, field parser.FieldPath) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.ConfirmedReadings[matchKey], field)
	if len(f.ConfirmedReadings[matchKey]) == 0 {
		delete(f.ConfirmedReadings, matchKey)
	}
	return nil
}

func (f *Fake) LoadFieldConfirmations() (map[string]db.ConfirmedReadings, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make(map[string]db.ConfirmedReadings, len(f.ConfirmedReadings))
	for key, fields := range f.ConfirmedReadings {
		out[key] = maps.Clone(fields)
	}
	return out, nil
}

// ── The player's own timestamped moments ──────────────────────────────────

func (f *Fake) UpsertMatchMoment(m db.MatchMoment) (db.MatchMoment, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.MatchMoments == nil {
		f.MatchMoments = map[string][]db.MatchMoment{}
	}
	// The id is the client's to mint, so the Fake enforces the same scope the
	// SQL WHERE does: an id already used on another match is refused rather
	// than silently rewriting that match's observation.
	for key, bucket := range f.MatchMoments {
		if key == m.MatchKey {
			continue
		}
		if slices.ContainsFunc(bucket, func(x db.MatchMoment) bool { return x.MomentID == m.MomentID }) {
			return db.MatchMoment{}, db.ErrMomentMatchMismatch
		}
	}
	now := nowRFC3339()
	m.CreatedAt, m.UpdatedAt = now, now
	bucket := f.MatchMoments[m.MatchKey]
	for i, prev := range bucket {
		if prev.MomentID == m.MomentID {
			m.CreatedAt = prev.CreatedAt
			bucket[i] = m
			return m, nil
		}
	}
	if m.MomentID == "" {
		m.MomentID = db.NewCoachNoteID()
	}
	f.MatchMoments[m.MatchKey] = append(bucket, m)
	return m, nil
}

func (f *Fake) DeleteMatchMoment(matchKey, momentID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	// Deleting from a match that never had a moment is a no-op, not a write:
	// assigning back would panic on the nil map, and the SQL store answers a
	// DELETE that matched nothing the same way.
	bucket, ok := f.MatchMoments[matchKey]
	if !ok {
		return nil
	}
	f.MatchMoments[matchKey] = slices.DeleteFunc(bucket,
		func(m db.MatchMoment) bool { return m.MomentID == momentID })
	return nil
}

func (f *Fake) LoadMatchMoments() (map[string][]db.MatchMoment, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := map[string][]db.MatchMoment{}
	for key, bucket := range f.MatchMoments {
		if len(bucket) == 0 {
			continue
		}
		// Reading order, matching the SQLStore's ORDER BY. Insertion order
		// looked harmless and was not: a moment added out of sequence read
		// back out of sequence here and in clock order there, so every
		// app-level ordering assertion measured the wrong store.
		ordered := slices.Clone(bucket)
		slices.SortStableFunc(ordered, func(a, b db.MatchMoment) int {
			if c := cmp.Compare(a.MatchClock, b.MatchClock); c != 0 {
				return c
			}
			return cmp.Compare(a.SortOrder, b.SortOrder)
		})
		out[key] = ordered
	}
	return out, nil
}

// ── Images a moment points at ─────────────────────────────────────────────
//
// Content-addressed, exactly as the SQLStore is: the same bytes are the same
// row. The digest is computed by db.MomentImageDigest so the two
// implementations cannot disagree about what "the same image" means — which
// is the whole reason the store owns the hashing rather than its callers.

func (f *Fake) PutMomentImage(raw []byte, mime string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !db.ServableImageType(mime) {
		return "", fmt.Errorf("%w: %s", db.ErrUnsupportedImageType, mime)
	}
	if len(raw) == 0 {
		return "", fmt.Errorf("%w: empty", db.ErrUnsupportedImageType)
	}
	if f.MomentImages == nil {
		f.MomentImages = map[string]db.MomentImage{}
	}
	sha := db.MomentImageDigest(raw)
	if _, seen := f.MomentImages[sha]; !seen {
		f.MomentImages[sha] = db.MomentImage{
			SHA256:    sha,
			Bytes:     slices.Clone(raw),
			MIME:      mime,
			ByteSize:  len(raw),
			CreatedAt: nowRFC3339(),
		}
	}
	return sha, nil
}

func (f *Fake) LoadMomentImage(sha string) (db.MomentImage, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	img, ok := f.MomentImages[sha]
	return img, ok, nil
}

func (f *Fake) PruneOrphanMomentImages(minAge time.Duration) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	referenced := map[string]bool{}
	// Every family the SQLStore consults, spelled once each. A Fake that
	// under-counts referrers prunes bytes the real store would keep, and every
	// app test built on it inherits the wrong semantics — which is exactly the
	// divergence class the contract suite exists to catch.
	for _, bucket := range f.MatchMoments { // match_moments
		noteImages(referenced, bucket)
	}
	for _, n := range f.MatchCoachNotes { // match_coach_note_moments
		noteImages(referenced, n.Moments)
	}
	for _, moments := range f.CoachNoteMoments { // coach_note_moments
		noteImages(referenced, moments)
	}
	for _, r := range f.SelfReviews { // self_review_note_moments
		for _, n := range r.Notes {
			noteImages(referenced, n.Moments)
		}
	}
	cutoff := time.Now().UTC().Add(-minAge).Format("2006-01-02T15:04:05Z")
	removed := 0
	for sha, img := range f.MomentImages {
		// Same grace period the SQLStore applies, and for the same reason: an
		// image exists before the moment that will name it does.
		if !referenced[sha] && img.CreatedAt <= cutoff {
			delete(f.MomentImages, sha)
			removed++
		}
	}
	return removed, nil
}

// noteImages collects the digests one family's moments point at. Generic over
// the row type because the four families carry the same field on four
// different structs — the shape the SQLStore expresses as four subqueries.
func noteImages[T interface{ ImageDigest() string }](into map[string]bool, moments []T) {
	for _, m := range moments {
		if sha := m.ImageDigest(); sha != "" {
			into[sha] = true
		}
	}
}

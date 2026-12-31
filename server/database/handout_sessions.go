package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/topi314/campfire-tools/internal/xrand"
	"github.com/topi314/campfire-tools/server/database/dbsqlc"
)

var (
	// ErrNoCodesLeft is returned by ClaimHandoutSession when none of the rewards has a code left.
	ErrNoCodesLeft = errors.New("no codes left")
	// ErrAddressLimit is returned by ClaimHandoutSession when as many people as the session allows claimed from the
	// same network address already.
	ErrAddressLimit = errors.New("too many claims from this address")
)

// How a hand-out session tells apart people who got codes already, see FindHandoutClaim.
const (
	RecognizeDevice      = "device"
	RecognizeBoth        = "both"
	RecognizeFingerprint = "fingerprint"
)

// FindHandoutClaim returns the claim of a person, by the way the session recognizes people:
//   - RecognizeDevice: the claim with one of the tags of their device. Only a device without any tag, like a private
//     window, is looked up by its fingerprint.
//   - RecognizeBoth: the claim with one of their tags, or else the one with their fingerprint, whatever tag they send.
//     Clearing the storage, a private window or a made-up tag then don't get anyone a second set of codes.
//   - RecognizeFingerprint: only the claim with their fingerprint; tags don't matter.
//
// It returns nil when they have none.
func FindHandoutClaim(ctx context.Context, q *dbsqlc.Queries, handoutSessionID int, recognize string, tags []string, fingerprint string) (*dbsqlc.HandoutClaim, error) {
	if len(tags) > 0 && recognize != RecognizeFingerprint {
		claim, err := q.GetHandoutClaimByTags(ctx, dbsqlc.GetHandoutClaimByTagsParams{ID: handoutSessionID, Tags: tags})
		if err == nil {
			return &claim, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("failed to get handout claim by tag: %w", err)
		}
	}

	if fingerprint != "" && (recognize != RecognizeDevice || len(tags) == 0) {
		claim, err := q.GetHandoutClaimByFingerprint(ctx, dbsqlc.GetHandoutClaimByFingerprintParams{ID: handoutSessionID, Fingerprint: fingerprint})
		if err == nil {
			return &claim, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("failed to get handout claim by fingerprint: %w", err)
		}
	}

	return nil, nil
}

// HandoutReward is a reward of a hand-out session with how many of its codes one person gets.
type HandoutReward struct {
	RewardID  int
	PerPerson int
}

// ClaimHandoutSession hands out the codes of the rewards to a person, or returns the claim they have already (created is
// false then). recognize and tags, the ones their device sent, find it, see FindHandoutClaim; a new claim is stored with
// newTag, the fingerprint and the (hashed) network address. It returns ErrAddressLimit when maxPerAddress claims came from that
// address already (0 allows any), and ErrNoCodesLeft when no reward has a code left.
func (d *Database) ClaimHandoutSession(ctx context.Context, handoutSessionID int, rewards []HandoutReward, recognize string, tags []string, newTag string, fingerprint string, address string, maxPerAddress int, username string) (claim dbsqlc.HandoutClaim, created bool, err error) {
	err = d.InTx(ctx, func(q *dbsqlc.Queries) error {
		if err := q.LockHandoutSession(ctx, handoutSessionID); err != nil {
			return fmt.Errorf("failed to lock session: %w", err)
		}

		existing, err := FindHandoutClaim(ctx, q, handoutSessionID, recognize, tags, fingerprint)
		if err != nil {
			return err
		}
		if existing != nil {
			claim = *existing
			return nil
		}

		if maxPerAddress > 0 {
			count, err := q.CountHandoutClaimsByAddress(ctx, dbsqlc.CountHandoutClaimsByAddressParams{ID: handoutSessionID, Address: address})
			if err != nil {
				return fmt.Errorf("failed to count handout claims of the address: %w", err)
			}
			if count >= maxPerAddress {
				return ErrAddressLimit
			}
		}

		// Recognizing only by fingerprint, a device whose tag has a claim already can be a new person to the session: its
		// new claim gets a tag of its own, as each tag has one claim at most.
		if recognize == RecognizeFingerprint {
			if _, err := q.GetHandoutClaimByTags(ctx, dbsqlc.GetHandoutClaimByTagsParams{ID: handoutSessionID, Tags: []string{newTag}}); err == nil {
				newTag = xrand.SecureCode(len(newTag))
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("failed to check the tag of the handout claim: %w", err)
			}
		}

		claim, err = q.InsertHandoutClaim(ctx, dbsqlc.InsertHandoutClaimParams{
			ID:          handoutSessionID,
			Tag:         newTag,
			Fingerprint: fingerprint,
			Address:     address,
			Username:    username,
		})
		if err != nil {
			return fmt.Errorf("failed to insert session claim: %w", err)
		}

		var total int64
		for _, reward := range rewards {
			n, err := q.ClaimRewardCodes(ctx, dbsqlc.ClaimRewardCodesParams{ClaimID: &claim.ID, ID: &reward.RewardID, Count: reward.PerPerson})
			if err != nil {
				return fmt.Errorf("failed to claim codes of reward %d: %w", reward.RewardID, err)
			}
			total += n
		}
		if total == 0 {
			return ErrNoCodesLeft
		}
		created = true
		return nil
	})
	return claim, created, err
}

// UpdateHandoutSession saves the settings of a session and replaces its rewards, each with how many codes one person
// gets (same order, same length). Codes people got already stay theirs.
func (d *Database) UpdateHandoutSession(ctx context.Context, params dbsqlc.UpdateHandoutSessionParams, rewardIDs []int, perPerson []int) error {
	return d.InTx(ctx, func(q *dbsqlc.Queries) error {
		if err := q.UpdateHandoutSession(ctx, params); err != nil {
			return fmt.Errorf("failed to update handout session: %w", err)
		}
		if err := q.DeleteHandoutSessionRewards(ctx, params.ID); err != nil {
			return fmt.Errorf("failed to remove handout session rewards: %w", err)
		}
		if err := q.InsertHandoutSessionRewards(ctx, dbsqlc.InsertHandoutSessionRewardsParams{ID: params.ID, RewardIds: rewardIDs, CodesPerPerson: perPerson}); err != nil {
			return fmt.Errorf("failed to add handout session rewards: %w", err)
		}
		return nil
	})
}

package db

import (
	"database/sql"
	"time"

	"github.com/biff999/grillomillo/backend/internal/models"
)

func CreateTasting(db *sql.DB, name string, createdBy int) (*models.Tasting, error) {
	t := &models.Tasting{}
	err := db.QueryRow(
		`INSERT INTO tastings (name, created_by) VALUES ($1, $2)
		 RETURNING id, name, created_by, created_at`,
		name, createdBy,
	).Scan(&t.ID, &t.Name, &t.CreatedBy, &t.CreatedAt)
	if err != nil {
		return nil, err
	}
	t.Locked = false
	return t, nil
}

func ListTastings(db *sql.DB) ([]models.TastingListEntry, error) {
	rows, err := db.Query(`
		SELECT t.id, t.name, t.created_by, u.name, t.created_at,
			(SELECT COUNT(*) FROM tasting_items WHERE tasting_id = t.id),
			(SELECT COUNT(*) FROM tasting_participants WHERE tasting_id = t.id)
		FROM tastings t
		JOIN users u ON u.id = t.created_by
		ORDER BY t.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tastings []models.TastingListEntry
	now := time.Now()
	for rows.Next() {
		var t models.TastingListEntry
		if err := rows.Scan(&t.ID, &t.Name, &t.CreatedBy, &t.CreatorName, &t.CreatedAt, &t.ItemCount, &t.ParticipantCnt); err != nil {
			return nil, err
		}
		t.Locked = now.After(t.CreatedAt.Add(7 * 24 * time.Hour))
		tastings = append(tastings, t)
	}
	return tastings, rows.Err()
}

func GetTasting(db *sql.DB, id int) (*models.TastingDetail, error) {
	detail := &models.TastingDetail{}
	err := db.QueryRow(
		`SELECT t.id, t.name, t.created_by, t.created_at, u.name
		 FROM tastings t JOIN users u ON u.id = t.created_by
		 WHERE t.id = $1`, id,
	).Scan(&detail.ID, &detail.Name, &detail.CreatedBy, &detail.CreatedAt, &detail.CreatorName)
	if err != nil {
		return nil, err
	}
	detail.Locked = time.Now().After(detail.CreatedAt.Add(7 * 24 * time.Hour))

	// Items
	itemRows, err := db.Query(
		`SELECT id, tasting_id, name, price FROM tasting_items WHERE tasting_id = $1 ORDER BY id`, id)
	if err != nil {
		return nil, err
	}
	defer itemRows.Close()

	for itemRows.Next() {
		var item models.TastingItemDetail
		if err := itemRows.Scan(&item.ID, &item.TastingID, &item.Name, &item.Price); err != nil {
			return nil, err
		}
		detail.Items = append(detail.Items, item)
	}
	if err := itemRows.Err(); err != nil {
		return nil, err
	}

	// Votes per item
	for i := range detail.Items {
		voteRows, err := db.Query(
			`SELECT v.user_id, u.name, u.avatar, v.score
			 FROM tasting_votes v JOIN users u ON u.id = v.user_id
			 WHERE v.tasting_item_id = $1 ORDER BY u.name`, detail.Items[i].ID)
		if err != nil {
			return nil, err
		}
		var total float64
		var count int
		for voteRows.Next() {
			var vote models.TastingVoteDetail
			if err := voteRows.Scan(&vote.UserID, &vote.UserName, &vote.UserAvatar, &vote.Score); err != nil {
				voteRows.Close()
				return nil, err
			}
			detail.Items[i].Votes = append(detail.Items[i].Votes, vote)
			total += vote.Score
			count++
		}
		voteRows.Close()
		if count > 0 {
			detail.Items[i].AvgScore = total / float64(count)
		}
	}

	// Compute ranks by average score (descending)
	// Simple insertion-style ranking
	for i := range detail.Items {
		rank := 1
		for j := range detail.Items {
			if detail.Items[j].AvgScore > detail.Items[i].AvgScore {
				rank++
			}
		}
		detail.Items[i].Rank = rank
	}

	// Participants
	partRows, err := db.Query(
		`SELECT tp.tasting_id, tp.user_id, u.name, u.avatar, tp.joined_at
		 FROM tasting_participants tp JOIN users u ON u.id = tp.user_id
		 WHERE tp.tasting_id = $1 ORDER BY tp.joined_at`, id)
	if err != nil {
		return nil, err
	}
	defer partRows.Close()
	for partRows.Next() {
		var p models.TastingParticipant
		if err := partRows.Scan(&p.TastingID, &p.UserID, &p.UserName, &p.UserAvatar, &p.JoinedAt); err != nil {
			return nil, err
		}
		detail.Participants = append(detail.Participants, p)
	}

	return detail, partRows.Err()
}

func AddTastingItem(db *sql.DB, tastingID int, name string, price *float64) (*models.TastingItem, error) {
	item := &models.TastingItem{}
	err := db.QueryRow(
		`INSERT INTO tasting_items (tasting_id, name, price) VALUES ($1, $2, $3)
		 RETURNING id, tasting_id, name, price`,
		tastingID, name, price,
	).Scan(&item.ID, &item.TastingID, &item.Name, &item.Price)
	if err != nil {
		return nil, err
	}
	return item, nil
}

func RemoveTastingItem(db *sql.DB, itemID int) error {
	_, err := db.Exec(`DELETE FROM tasting_items WHERE id = $1`, itemID)
	return err
}

func JoinTasting(db *sql.DB, tastingID, userID int) error {
	_, err := db.Exec(
		`INSERT INTO tasting_participants (tasting_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		tastingID, userID)
	return err
}

func UpsertVote(db *sql.DB, tastingItemID, userID int, score float64) error {
	_, err := db.Exec(
		`INSERT INTO tasting_votes (tasting_item_id, user_id, score) VALUES ($1, $2, $3)
		 ON CONFLICT (tasting_item_id, user_id) DO UPDATE SET score = $3`,
		tastingItemID, userID, score)
	return err
}

func GetTastingCreator(db *sql.DB, tastingID int) (int, error) {
	var creatorID int
	err := db.QueryRow(`SELECT created_by FROM tastings WHERE id = $1`, tastingID).Scan(&creatorID)
	return creatorID, err
}

func GetTastingCreatedAt(db *sql.DB, tastingID int) (time.Time, error) {
	var t time.Time
	err := db.QueryRow(`SELECT created_at FROM tastings WHERE id = $1`, tastingID).Scan(&t)
	return t, err
}

func IsParticipant(db *sql.DB, tastingID, userID int) (bool, error) {
	var exists bool
	err := db.QueryRow(
		`SELECT EXISTS(SELECT 1 FROM tasting_participants WHERE tasting_id = $1 AND user_id = $2)`,
		tastingID, userID).Scan(&exists)
	return exists, err
}

func GetTastingItemTastingID(db *sql.DB, itemID int) (int, error) {
	var tastingID int
	err := db.QueryRow(`SELECT tasting_id FROM tasting_items WHERE id = $1`, itemID).Scan(&tastingID)
	return tastingID, err
}

func DeleteTasting(db *sql.DB, id int) error {
	result, err := db.Exec("DELETE FROM tastings WHERE id = $1", id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

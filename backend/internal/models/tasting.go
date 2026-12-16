package models

import "time"

type Tasting struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	CreatedBy int       `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
	Locked    bool      `json:"locked"`
}

type TastingItem struct {
	ID        int      `json:"id"`
	TastingID int      `json:"tasting_id"`
	Name      string   `json:"name"`
	Price     *float64 `json:"price,omitempty"`
}

type TastingVote struct {
	ID            int     `json:"id"`
	TastingItemID int     `json:"tasting_item_id"`
	UserID        int     `json:"user_id"`
	Score         float64 `json:"score"`
}

type TastingParticipant struct {
	TastingID  int       `json:"tasting_id"`
	UserID     int       `json:"user_id"`
	UserName   string    `json:"user_name"`
	UserAvatar *string   `json:"user_avatar"`
	JoinedAt   time.Time `json:"joined_at"`
}

// TastingDetail is the full tasting with items, votes, participants and stats.
type TastingDetail struct {
	Tasting
	CreatorName  string               `json:"creator_name"`
	Items        []TastingItemDetail  `json:"items"`
	Participants []TastingParticipant `json:"participants"`
}

type TastingItemDetail struct {
	TastingItem
	Votes    []TastingVoteDetail `json:"votes"`
	AvgScore float64             `json:"avg_score"`
	Rank     int                 `json:"rank"`
}

type TastingVoteDetail struct {
	UserID     int     `json:"user_id"`
	UserName   string  `json:"user_name"`
	UserAvatar *string `json:"user_avatar"`
	Score      float64 `json:"score"`
}

type TastingListEntry struct {
	ID             int       `json:"id"`
	Name           string    `json:"name"`
	CreatedBy      int       `json:"created_by"`
	CreatorName    string    `json:"creator_name"`
	CreatedAt      time.Time `json:"created_at"`
	Locked         bool      `json:"locked"`
	ItemCount      int       `json:"item_count"`
	ParticipantCnt int       `json:"participant_count"`
}

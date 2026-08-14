package db

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var (
	ErrNotYourItem   = errors.New("that item is not yours")
	ErrOwnItem       = errors.New("you cannot trade with yourself")
	ErrNotPending    = errors.New("this trade is no longer pending")
	ErrNotYourTrade  = errors.New("this trade is not yours to answer")
	ErrItemUnavailab = errors.New("that item is no longer available")
)

const tradeSelect = `
SELECT TradeId, ProposerId, p.Name, ReceiverId, r.Name,
       OfferedItemId, WantedItemId, Message, Status, Trade.CreatedAt,
       COALESCE(RespondedAt, '')
  FROM Trade
       JOIN User p ON p.UserId = Trade.ProposerId
       JOIN User r ON r.UserId = Trade.ReceiverId`

func scanTradeRow(row interface{ Scan(...any) error }) (Trade, int64, int64, error) {
	var (
		t             Trade
		offeredItemId int64
		wantedItemId  int64
	)
	err := row.Scan(
		&t.Id, &t.ProposerId, &t.ProposerName, &t.ReceiverId, &t.ReceiverName,
		&offeredItemId, &wantedItemId, &t.Message, &t.Status, &t.CreatedAt, &t.RespondedAt,
	)
	return t, offeredItemId, wantedItemId, err
}

// ProposeTrade records "I give you my offeredItem for your wantedItem".
//
// Both sides are validated here: the offered item must belong to the proposer,
// the wanted item must not, and neither may already be traded away.
func (s *Store) ProposeTrade(proposerId, offeredItemId, wantedItemId int64, message string) (Trade, error) {
	offered, err := s.ItemById(offeredItemId, 0)
	if err != nil {
		return Trade{}, err
	}
	wanted, err := s.ItemById(wantedItemId, 0)
	if err != nil {
		return Trade{}, err
	}

	if offered.OwnerId != proposerId {
		return Trade{}, ErrNotYourItem
	}
	if wanted.OwnerId == proposerId {
		return Trade{}, ErrOwnItem
	}
	if offered.Traded || wanted.Traded {
		return Trade{}, ErrItemUnavailab
	}

	res, err := s.DB.Exec(
		`INSERT INTO Trade (ProposerId, ReceiverId, OfferedItemId, WantedItemId, Message)
		 VALUES (?, ?, ?, ?, ?)`,
		proposerId, wanted.OwnerId, offeredItemId, wantedItemId, message,
	)
	if err != nil {
		return Trade{}, fmt.Errorf("inserting trade: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Trade{}, err
	}
	return s.TradeById(id, proposerId)
}

// RespondToTrade accepts or declines a pending trade. Only the receiver may.
func (s *Store) RespondToTrade(tradeId, userId int64, accept bool) (Trade, error) {
	trade, err := s.TradeById(tradeId, userId)
	if err != nil {
		return Trade{}, err
	}
	if trade.ReceiverId != userId {
		return Trade{}, ErrNotYourTrade
	}
	if trade.Status != TradePending {
		return Trade{}, ErrNotPending
	}

	status := TradeDeclined
	if accept {
		status = TradeAccepted
	}

	_, err = s.DB.Exec(
		`UPDATE Trade SET Status = ?, RespondedAt = ? WHERE TradeId = ?`,
		status, time.Now().UTC().Format(time.RFC3339), tradeId,
	)
	if err != nil {
		return Trade{}, err
	}

	if accept {
		// both items are spoken for now, and any other pending proposal
		// involving them is no longer meaningful
		if _, err := s.DB.Exec(
			`UPDATE Item SET Traded = 1 WHERE ItemId IN (?, ?)`,
			trade.OfferedItem.Id, trade.WantedItem.Id,
		); err != nil {
			return Trade{}, err
		}
		if _, err := s.DB.Exec(
			`UPDATE Trade SET Status = ?, RespondedAt = ?
			  WHERE Status = ? AND TradeId != ?
			    AND (OfferedItemId IN (?, ?) OR WantedItemId IN (?, ?))`,
			TradeCancelled, time.Now().UTC().Format(time.RFC3339), TradePending, tradeId,
			trade.OfferedItem.Id, trade.WantedItem.Id,
			trade.OfferedItem.Id, trade.WantedItem.Id,
		); err != nil {
			return Trade{}, err
		}
	}

	return s.TradeById(tradeId, userId)
}

// CancelTrade withdraws a proposal. Only the proposer may, and only while pending.
func (s *Store) CancelTrade(tradeId, userId int64) (Trade, error) {
	trade, err := s.TradeById(tradeId, userId)
	if err != nil {
		return Trade{}, err
	}
	if trade.ProposerId != userId {
		return Trade{}, ErrNotYourTrade
	}
	if trade.Status != TradePending {
		return Trade{}, ErrNotPending
	}

	_, err = s.DB.Exec(
		`UPDATE Trade SET Status = ?, RespondedAt = ? WHERE TradeId = ?`,
		TradeCancelled, time.Now().UTC().Format(time.RFC3339), tradeId,
	)
	if err != nil {
		return Trade{}, err
	}
	return s.TradeById(tradeId, userId)
}

// TradeById loads a trade. viewerId decides whether contact details come along:
// only participants of an *accepted* trade see the other person's details.
func (s *Store) TradeById(tradeId, viewerId int64) (Trade, error) {
	row := s.DB.QueryRow(tradeSelect+"\n WHERE TradeId = ?", tradeId)
	trade, offeredId, wantedId, err := scanTradeRow(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Trade{}, ErrNotFound
	}
	if err != nil {
		return Trade{}, err
	}

	if trade.OfferedItem, err = s.ItemById(offeredId, 0); err != nil {
		return Trade{}, err
	}
	if trade.WantedItem, err = s.ItemById(wantedId, 0); err != nil {
		return Trade{}, err
	}

	if err := s.attachContact(&trade, viewerId); err != nil {
		return Trade{}, err
	}
	return trade, nil
}

// TradesForUser lists everything the user is involved in, newest first.
func (s *Store) TradesForUser(userId int64) ([]Trade, error) {
	rows, err := s.DB.Query(
		tradeSelect+"\n WHERE ProposerId = ? OR ReceiverId = ?\n ORDER BY Trade.CreatedAt DESC, TradeId DESC",
		userId, userId,
	)
	if err != nil {
		return nil, fmt.Errorf("querying trades: %w", err)
	}
	defer rows.Close()

	type pending struct {
		trade     Trade
		offeredId int64
		wantedId  int64
	}
	var found []pending
	for rows.Next() {
		trade, offeredId, wantedId, err := scanTradeRow(rows)
		if err != nil {
			return nil, err
		}
		found = append(found, pending{trade, offeredId, wantedId})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	trades := []Trade{}
	for _, p := range found {
		trade := p.trade
		if trade.OfferedItem, err = s.ItemById(p.offeredId, 0); err != nil {
			return nil, err
		}
		if trade.WantedItem, err = s.ItemById(p.wantedId, 0); err != nil {
			return nil, err
		}
		if err := s.attachContact(&trade, userId); err != nil {
			return nil, err
		}
		trades = append(trades, trade)
	}
	return trades, nil
}

// attachContact is the single place where contact details are handed out.
//
// Rules: the trade must be accepted, and the viewer must be one of the two
// participants. They then get the *other* person's details.
func (s *Store) attachContact(trade *Trade, viewerId int64) error {
	if viewerId == 0 || trade.Status != TradeAccepted {
		return nil
	}

	var otherId int64
	switch viewerId {
	case trade.ProposerId:
		otherId = trade.ReceiverId
	case trade.ReceiverId:
		otherId = trade.ProposerId
	default:
		return nil // not your trade, no contacts for you
	}

	other, err := s.UserById(otherId)
	if err != nil {
		return err
	}
	contact := other.Contact()
	trade.Contact = &contact
	return nil
}

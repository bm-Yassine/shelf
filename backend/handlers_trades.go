package main

import (
	"errors"
	"net/http"
	"strconv"

	"server/db"
)

type tradeRequest struct {
	OfferedItemId int64  `json:"offeredItemId"`
	WantedItemId  int64  `json:"wantedItemId"`
	Message       string `json:"message"`
}

// postTrade proposes "my item for yours".
func (a *app) postTrade(w http.ResponseWriter, r *http.Request, user db.User) {
	var req tradeRequest
	if err := decodeJSON(w, r, &req); err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.OfferedItemId <= 0 || req.WantedItemId <= 0 {
		errorJSON(w, http.StatusBadRequest, "pick what you offer and what you want")
		return
	}
	if len(req.Message) > 500 {
		errorJSON(w, http.StatusBadRequest, "keep the message under 500 characters")
		return
	}

	trade, err := a.store.ProposeTrade(user.Id, req.OfferedItemId, req.WantedItemId, trimmed(req.Message))
	if err != nil {
		switch {
		case errors.Is(err, db.ErrNotFound):
			errorJSON(w, http.StatusNotFound, "one of those items doesn't exist")
		case errors.Is(err, db.ErrNotYourItem):
			errorJSON(w, http.StatusForbidden, "you can only offer your own items")
		case errors.Is(err, db.ErrOwnItem):
			errorJSON(w, http.StatusBadRequest, "that item is already yours")
		case errors.Is(err, db.ErrItemUnavailab):
			errorJSON(w, http.StatusConflict, "one of those items has already been traded")
		default:
			errorJSON(w, http.StatusInternalServerError, "could not start the trade")
		}
		return
	}
	writeJSON(w, http.StatusCreated, trade)
}

// getTrades lists the logged-in user's trades, both directions.
func (a *app) getTrades(w http.ResponseWriter, _ *http.Request, user db.User) {
	trades, err := a.store.TradesForUser(user.Id)
	if err != nil {
		errorJSON(w, http.StatusInternalServerError, "could not load your trades")
		return
	}
	writeJSON(w, http.StatusOK, trades)
}

// getTrade returns one trade - and only to the two people in it.
func (a *app) getTrade(w http.ResponseWriter, r *http.Request, user db.User) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid trade id")
		return
	}

	trade, err := a.store.TradeById(id, user.Id)
	if err != nil {
		errorJSON(w, http.StatusNotFound, "no such trade")
		return
	}
	if trade.ProposerId != user.Id && trade.ReceiverId != user.Id {
		// don't even confirm it exists
		errorJSON(w, http.StatusNotFound, "no such trade")
		return
	}
	writeJSON(w, http.StatusOK, trade)
}

// postTradeResponse handles accept / decline (receiver) and cancel (proposer).
func (a *app) postTradeResponse(w http.ResponseWriter, r *http.Request, user db.User) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		errorJSON(w, http.StatusBadRequest, "invalid trade id")
		return
	}

	action := r.PathValue("action")

	var trade db.Trade
	switch action {
	case "accept":
		trade, err = a.store.RespondToTrade(id, user.Id, true)
	case "decline":
		trade, err = a.store.RespondToTrade(id, user.Id, false)
	case "cancel":
		trade, err = a.store.CancelTrade(id, user.Id)
	default:
		errorJSON(w, http.StatusBadRequest, "unknown action")
		return
	}

	if err != nil {
		switch {
		case errors.Is(err, db.ErrNotFound):
			errorJSON(w, http.StatusNotFound, "no such trade")
		case errors.Is(err, db.ErrNotYourTrade):
			errorJSON(w, http.StatusForbidden, "that trade isn't yours to answer")
		case errors.Is(err, db.ErrNotPending):
			errorJSON(w, http.StatusConflict, "this trade has already been answered")
		default:
			errorJSON(w, http.StatusInternalServerError, "could not update the trade")
		}
		return
	}
	writeJSON(w, http.StatusOK, trade)
}

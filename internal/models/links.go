package models

import (
	"context"
	"github.com/ntiGideon/ent"
	"github.com/ntiGideon/ent/click"
	"github.com/ntiGideon/ent/link"
	"github.com/ntiGideon/ent/user"
)

type LinkModel struct {
	DB *ent.Client
}

func (m *LinkModel) CreateLink(ctx context.Context, dto *CreateLinkDto, userId int) (*ent.Link, error) {
	existingLink, err := m.DB.Link.Query().
		Where(link.URL(dto.URL)).
		First(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return nil, err
	}
	if existingLink != nil {
		return nil, ErrLinkAlreadyExists
	}

	// Get the highest current order to place new link at the end
	maxOrder, err := m.DB.Link.Query().
		Where(link.HasUserWith(user.ID(userId))).
		Aggregate(ent.Max(link.FieldOrder)).
		Int(ctx)
	if err != nil {
		maxOrder = 0
	}

	newLink, err := m.DB.Link.Create().
		SetTitle(dto.Title).
		SetURL(dto.URL).
		SetDescription(dto.Description).
		SetIcon(dto.Icon).
		SetUserID(userId).
		SetOrder(maxOrder + 1).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return newLink, nil
}

func (m *LinkModel) GetLinksByUser(ctx context.Context, userId int) ([]*ent.Link, error) {
	links, err := m.DB.Link.Query().
		Where(link.HasUserWith(user.ID(userId))).
		Order(ent.Asc(link.FieldOrder)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return links, nil
}

func (m *LinkModel) GetRecentClicksByUser(ctx context.Context, userId int) ([]*ent.Click, error) {
	clicks, err := m.DB.Click.Query().
		Where(click.HasLinkWith(link.HasUserWith(user.ID(userId)))).
		Order(ent.Desc(click.FieldTimestamp)).
		Limit(10).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return clicks, nil
}

func (m *LinkModel) ToggleLinkStatus(ctx context.Context, linkId int, userId int) error {
	linkData, err := m.DB.Link.
		Query().
		Where(link.And(link.ID(linkId), link.HasUserWith(user.ID(userId)))).
		First(ctx)
	if err != nil {
		return LinkIDNotFoundError
	}

	newStatus := link.StatusActive
	if linkData.Status == link.StatusActive {
		newStatus = link.StatusInactive
	}

	_, err = m.DB.Link.
		UpdateOneID(linkId).
		SetStatus(newStatus).
		Save(ctx)
	if err != nil {
		return FailedToUpdateLinkError
	}
	return nil
}

func (m *LinkModel) ReOrderLink(ctx context.Context, dto ReorderData, userId int) error {
	// Verify all links belong to the user
	for i, linkID := range dto.LinkIDs {
		exists, err := m.DB.Link.
			Query().
			Where(link.And(link.ID(linkID), link.HasUserWith(user.ID(userId)))).
			Exist(ctx)
		if err != nil || !exists {
			return err
		}

		// Update each link's order
		_, err = m.DB.Link.
			UpdateOneID(linkID).
			SetOrder(i + 1).
			Save(ctx)
		if err != nil {
			return err
		}
	}
	return nil
}

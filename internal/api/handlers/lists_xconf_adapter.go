package handlers

import (
	"context"

	"github.com/stepherg/devicemgr/internal/backend/xconfadmin"
	"github.com/stepherg/devicemgr/internal/domain"
)

type XConfMacListClient struct{ c *xconfadmin.Client }

func NewXConfMacListClient(c *xconfadmin.Client) *XConfMacListClient { return &XConfMacListClient{c} }

func (x *XConfMacListClient) ListMacLists(rctx any) ([]*domain.MacList, error) {
	return x.c.ListMacLists(rctx.(context.Context))
}
func (x *XConfMacListClient) CreateMacList(rctx any, l *domain.MacList) error {
	return x.c.CreateMacList(rctx.(context.Context), l)
}
func (x *XConfMacListClient) GetMacList(rctx any, id string) (*domain.MacList, error) {
	return x.c.GetMacList(rctx.(context.Context), id)
}
func (x *XConfMacListClient) UpdateMacList(rctx any, l *domain.MacList) error {
	return x.c.UpdateMacList(rctx.(context.Context), l)
}
func (x *XConfMacListClient) DeleteMacList(rctx any, id string) error {
	return x.c.DeleteMacList(rctx.(context.Context), id)
}
func (x *XConfMacListClient) AddMacListEntries(rctx any, id string, entries []string) error {
	return x.c.AddMacListEntries(rctx.(context.Context), id, entries)
}
func (x *XConfMacListClient) RemoveMacListEntries(rctx any, id string, entries []string) error {
	return x.c.RemoveMacListEntries(rctx.(context.Context), id, entries)
}

type XConfIPGroupClient struct{ c *xconfadmin.Client }

func NewXConfIPGroupClient(c *xconfadmin.Client) *XConfIPGroupClient { return &XConfIPGroupClient{c} }

func (x *XConfIPGroupClient) ListIPGroups(rctx any) ([]*domain.IPAddressGroup, error) {
	return x.c.ListIPGroups(rctx.(context.Context))
}
func (x *XConfIPGroupClient) CreateIPGroup(rctx any, g *domain.IPAddressGroup) error {
	return x.c.CreateIPGroup(rctx.(context.Context), g)
}
func (x *XConfIPGroupClient) GetIPGroup(rctx any, id string) (*domain.IPAddressGroup, error) {
	return x.c.GetIPGroup(rctx.(context.Context), id)
}
func (x *XConfIPGroupClient) UpdateIPGroup(rctx any, g *domain.IPAddressGroup) error {
	return x.c.UpdateIPGroup(rctx.(context.Context), g)
}
func (x *XConfIPGroupClient) DeleteIPGroup(rctx any, id string) error {
	return x.c.DeleteIPGroup(rctx.(context.Context), id)
}
func (x *XConfIPGroupClient) AddIPGroupEntries(rctx any, id string, entries []string) error {
	return x.c.AddIPGroupEntries(rctx.(context.Context), id, entries)
}
func (x *XConfIPGroupClient) RemoveIPGroupEntries(rctx any, id string, entries []string) error {
	return x.c.RemoveIPGroupEntries(rctx.(context.Context), id, entries)
}

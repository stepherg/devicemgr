package xconfadmin

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/stepherg/devicemgr/internal/domain"
)

const (
	// MAC lists (aka nsLists)
	macListsPath           = "/xconfAdminService/nsLists"
	macListsByIDPath       = "/xconfAdminService/nsLists/%s"
	macListsAddDataPath    = "/xconfAdminService/updates/nsLists/%s/addData"
	macListsRemoveDataPath = "/xconfAdminService/updates/nsLists/%s/removeData"

	// IP address groups
	ipGroupsPath          = "/xconfAdminService/ipAddressGroups"
	ipGroupsV2Path        = "/xconfAdminService/v2/ipAddressGroups"
	ipGroupByIDPath       = "/xconfAdminService/ipAddressGroups/%s"
	ipGroupByIDV2Path     = "/xconfAdminService/v2/ipAddressGroups/%s"
	ipGroupAddDataPath    = "/xconfAdminService/updates/ipAddressGroups/%s/addData"
	ipGroupRemoveDataPath = "/xconfAdminService/updates/ipAddressGroups/%s/removeData"
)

// ==================== MAC Lists ====================

func (c *Client) ListMacLists(ctx context.Context) ([]*domain.MacList, error) {
	resp, err := c.baseClient.Get(ctx, macListsPath)
	if err != nil {
		return nil, fmt.Errorf("list mac lists: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(b))
	}
	var xlists []*MacList
	if err := json.NewDecoder(resp.Body).Decode(&xlists); err != nil {
		return nil, fmt.Errorf("decode mac lists: %w", err)
	}
	res := make([]*domain.MacList, 0, len(xlists))
	for _, xl := range xlists {
		res = append(res, &domain.MacList{ID: xl.ID, Name: xl.Name, MacAddresses: xl.MacParts})
	}
	return res, nil
}

func (c *Client) CreateMacList(ctx context.Context, list *domain.MacList) error {
	payload := &MacList{ID: list.ID, Name: list.Name, MacParts: list.MacAddresses, ApplicationType: "STB"}
	resp, err := c.baseClient.Post(ctx, macListsPath, payload)
	if err != nil {
		return fmt.Errorf("create mac list: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(b))
	}
	return nil
}

func (c *Client) GetMacList(ctx context.Context, id string) (*domain.MacList, error) {
	path := fmt.Sprintf(macListsByIDPath, id)
	resp, err := c.baseClient.Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("get mac list %s: %w", id, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(b))
	}
	var xl MacList
	if err := json.NewDecoder(resp.Body).Decode(&xl); err != nil {
		return nil, fmt.Errorf("decode mac list: %w", err)
	}
	return &domain.MacList{ID: xl.ID, Name: xl.Name, MacAddresses: xl.MacParts}, nil
}

func (c *Client) UpdateMacList(ctx context.Context, list *domain.MacList) error {
	payload := &MacList{ID: list.ID, Name: list.Name, MacParts: list.MacAddresses, ApplicationType: "STB"}
	resp, err := c.baseClient.Put(ctx, macListsPath, payload)
	if err != nil {
		return fmt.Errorf("update mac list: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(b))
	}
	return nil
}

func (c *Client) DeleteMacList(ctx context.Context, id string) error {
	path := fmt.Sprintf(macListsByIDPath, id)
	resp, err := c.baseClient.Delete(ctx, path)
	if err != nil {
		return fmt.Errorf("delete mac list %s: %w", id, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(b))
	}
	return nil
}

func (c *Client) AddMacListEntries(ctx context.Context, id string, entries []string) error {
	body := map[string]any{"data": entries}
	path := fmt.Sprintf(macListsAddDataPath, id)
	resp, err := c.baseClient.Post(ctx, path, body)
	if err != nil {
		return fmt.Errorf("add mac data: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(b))
	}
	return nil
}

func (c *Client) RemoveMacListEntries(ctx context.Context, id string, entries []string) error {
	body := map[string]any{"data": entries}
	path := fmt.Sprintf(macListsRemoveDataPath, id)
	resp, err := c.baseClient.Post(ctx, path, body)
	if err != nil {
		return fmt.Errorf("remove mac data: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(b))
	}
	return nil
}

// ==================== IP Address Groups ====================

func (c *Client) ListIPGroups(ctx context.Context) ([]*domain.IPAddressGroup, error) {
	resp, err := c.baseClient.Get(ctx, ipGroupsPath)
	if err != nil {
		return nil, fmt.Errorf("list ip groups: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(b))
	}
	var xgroups []*IPAddressGroup
	if err := json.NewDecoder(resp.Body).Decode(&xgroups); err != nil {
		return nil, fmt.Errorf("decode ip groups: %w", err)
	}
	res := make([]*domain.IPAddressGroup, 0, len(xgroups))
	for _, xg := range xgroups {
		res = append(res, &domain.IPAddressGroup{ID: xg.ID, Name: xg.Name, IPs: xg.IPs})
	}
	return res, nil
}

func (c *Client) CreateIPGroup(ctx context.Context, g *domain.IPAddressGroup) error {
	payload := &IPAddressGroup{ID: g.ID, Name: g.Name, IPs: g.IPs, ApplicationType: "STB"}
	// XConf supports v1 or v2; prefer v2 for updates when possible
	resp, err := c.baseClient.Post(ctx, ipGroupsV2Path, payload)
	if err != nil {
		return fmt.Errorf("create ip group: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(b))
	}
	return nil
}

func (c *Client) GetIPGroup(ctx context.Context, id string) (*domain.IPAddressGroup, error) {
	path := fmt.Sprintf(ipGroupByIDPath, id)
	resp, err := c.baseClient.Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("get ip group %s: %w", id, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(b))
	}
	var xg IPAddressGroup
	if err := json.NewDecoder(resp.Body).Decode(&xg); err != nil {
		return nil, fmt.Errorf("decode ip group: %w", err)
	}
	return &domain.IPAddressGroup{ID: xg.ID, Name: xg.Name, IPs: xg.IPs}, nil
}

func (c *Client) UpdateIPGroup(ctx context.Context, g *domain.IPAddressGroup) error {
	payload := &IPAddressGroup{ID: g.ID, Name: g.Name, IPs: g.IPs, ApplicationType: "STB"}
	resp, err := c.baseClient.Put(ctx, ipGroupsV2Path, payload)
	if err != nil {
		return fmt.Errorf("update ip group: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(b))
	}
	return nil
}

func (c *Client) DeleteIPGroup(ctx context.Context, id string) error {
	// Try v2 first, fallback to v1
	path := fmt.Sprintf(ipGroupByIDV2Path, id)
	resp, err := c.baseClient.Delete(ctx, path)
	if err != nil {
		return fmt.Errorf("delete ip group %s: %w", id, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		// fallback to v1 path
		pathV1 := fmt.Sprintf(ipGroupByIDPath, id)
		resp2, err2 := c.baseClient.Delete(ctx, pathV1)
		if err2 != nil {
			return fmt.Errorf("delete ip group v1 %s: %w", id, err2)
		}
		defer resp2.Body.Close()
		if resp2.StatusCode != http.StatusOK && resp2.StatusCode != http.StatusNoContent {
			b, _ := io.ReadAll(resp2.Body)
			return fmt.Errorf("unexpected status %d: %s", resp2.StatusCode, string(b))
		}
	}
	return nil
}

func (c *Client) AddIPGroupEntries(ctx context.Context, id string, entries []string) error {
	body := map[string]any{"data": entries}
	path := fmt.Sprintf(ipGroupAddDataPath, id)
	resp, err := c.baseClient.Post(ctx, path, body)
	if err != nil {
		return fmt.Errorf("add ip data: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(b))
	}
	return nil
}

func (c *Client) RemoveIPGroupEntries(ctx context.Context, id string, entries []string) error {
	body := map[string]any{"data": entries}
	path := fmt.Sprintf(ipGroupRemoveDataPath, id)
	resp, err := c.baseClient.Post(ctx, path, body)
	if err != nil {
		return fmt.Errorf("remove ip data: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(b))
	}
	return nil
}

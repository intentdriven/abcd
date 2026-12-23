package oracle

// weekly_limit.go changes the weekly spending limit of a provider block
// already configured (iss-2612181504252516): the one member a person changes
// after a setup, through the same locked writer as the block and the uses. It
// touches no key and makes no call.

import (
	"encoding/json"
	"fmt"

	"github.com/intentdriven/abcd/internal/core/layered"
)

// SetWeeklyLimit sets provider's weekly_limit_usd to *usd, or removes the
// member when usd is nil so the shipped default applies. The provider must be
// configured, and a figure that is not a positive amount in US dollars is
// refused before anything is written. Every other member stays as it was.
func SetWeeklyLimit(roots layered.Roots, provider string, usd *float64) error {
	if usd != nil {
		if err := checkWeeklyLimit(*usd); err != nil {
			return fmt.Errorf("oracle adapter: provider %s: %w; nothing was written", provider, err)
		}
	}
	cfg, err := LoadAPI(roots)
	if err != nil {
		return fmt.Errorf("%w; fix the configuration before changing a provider's weekly limit", err)
	}
	if _, ok := cfg.providers[provider]; !ok {
		return fmt.Errorf("oracle adapter: provider %s is not configured in %s, so it has no weekly limit to change; set it up first",
			layered.BoundKey(provider), layered.Config.MachineOrigin())
	}
	return editMachineOracle(roots.Home, func(origin string, oracleObj map[string]json.RawMessage) error {
		api := map[string]json.RawMessage{}
		if v, ok := oracleObj["api"]; ok {
			if err := json.Unmarshal(v, &api); err != nil || api == nil {
				return fmt.Errorf("oracle adapter: %s: oracle.api is not an object, so the weekly limit was not written", origin)
			}
		}
		raw, ok := api[provider]
		if !ok {
			return fmt.Errorf("oracle adapter: provider %s is not configured in %s, so the weekly limit was not written", provider, origin)
		}
		block := map[string]json.RawMessage{}
		if err := json.Unmarshal(raw, &block); err != nil || block == nil {
			return fmt.Errorf("oracle adapter: %s: oracle.api.%s is not an object, so the weekly limit was not written", origin, provider)
		}
		if usd == nil {
			delete(block, WeeklyLimitKey)
		} else if block[WeeklyLimitKey], err = json.Marshal(*usd); err != nil {
			return err
		}
		if api[provider], err = json.Marshal(block); err != nil {
			return err
		}
		oracleObj["api"], err = json.Marshal(api)
		return err
	})
}

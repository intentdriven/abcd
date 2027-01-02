package oracle

// converse.go is Call for a conversation that offers the model tools
// (itd-2612241131523235): the same admission, key, denylist and record, over
// a client whose protocol has tools of its own.

import (
	"context"
	"fmt"

	"github.com/intentdriven/abcd/internal/adapter/modelapi"
	"github.com/intentdriven/abcd/internal/core/credential"
)

// Converse sends req through its target's provider, offering talk's tools,
// and returns the answer the contract admitted and the conversation's record,
// its counts summed over every request. It refuses before any call what Call
// refuses, and a provider whose protocol offers a model no tool. A model
// oracle.denylist refuses ends the conversation at the first request it is
// reported on, before anything further is handed over.
func (c *APIConfig) Converse(ctx context.Context, creds credential.Source, req CallRequest, talk modelapi.Talk, opts ...modelapi.Option) ([]byte, CallRecord, error) {
	t := req.Target
	refuse := func(err error) ([]byte, CallRecord, error) {
		return nil, CallRecord{}, modelapi.RefusedBeforeCall(modelapi.OwnWords(err))
	}
	if err := c.Admit(t.Provider, t.Model); err != nil {
		return refuse(fmt.Errorf("oracle adapter: %s/%s is refused before any call: %w", t.Provider, t.Model, err))
	}
	p := c.providers[t.Provider]
	key, err := resolveKey(creds, p)
	if err != nil {
		return refuse(err)
	}
	k, err := kindOf(p)
	if err != nil {
		return refuse(fmt.Errorf("oracle adapter: provider %s: %w", p.Name, err))
	}
	client, err := k.Open(p, key, opts...)
	if err != nil {
		return refuse(fmt.Errorf("oracle adapter: provider %s: %w", p.Name, err))
	}
	converser, ok := client.(modelapi.Converser)
	if !ok {
		return refuse(fmt.Errorf("oracle adapter: provider %s speaks %s, over which abcd offers a model no tool, so nothing is sent", p.Name, k.Name))
	}
	res, err := converser.Converse(ctx, modelapi.Request{Model: t.Model, Brief: req.Brief, Settings: req.Settings},
		deniedTalk{Talk: talk, provider: p.Name, asked: t.Model, denylist: c.denylist}, req.Contract)
	if err != nil {
		return nil, CallRecord{}, fmt.Errorf("oracle adapter: provider %s, model %s: %w", p.Name, t.Model, err)
	}
	rec := callRecord(p, req.Brief, req.Settings, res, nil)
	rec.Credential = p.Key
	return res.Content, rec, nil
}

// deniedTalk is a conversation held to oracle.denylist at every request.
type deniedTalk struct {
	modelapi.Talk
	provider, asked string
	denylist        []DenyEntry
}

// Done tells the caller of the request first, so that what it cost is
// counted, and then refuses a denied model.
func (d deniedTalk) Done(r modelapi.Round) error {
	if err := d.Talk.Done(r); err != nil {
		return err
	}
	if r.Model == "" {
		return nil
	}
	if e, denied := Denied(d.denylist, r.Model); denied {
		return fmt.Errorf("oracle adapter: provider %s was asked for %s and reported answering with %s, which %s refuses (%s, from %s); "+
			"nothing further is sent and no answer is used", d.provider, d.asked, r.Model, denylistKey, e.Pattern, e.Origin)
	}
	return nil
}

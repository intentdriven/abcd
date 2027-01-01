package matrix

import "context"

// toldKey carries, in a launch's context, the word on the fence the person was
// told before it.
type toldKey struct{}

// Told is ctx saying what the person was told of the fence before a launch made
// under it: whether the run asks for one. The launch holds to that word, and
// starts nothing where the configuration it reads by then says otherwise.
func Told(ctx context.Context, fenced bool) context.Context {
	return context.WithValue(ctx, toldKey{}, fenced)
}

// toldWord is the word ctx carries, nil where the person was told none.
func toldWord(ctx context.Context) *bool {
	if fenced, ok := ctx.Value(toldKey{}).(bool); ok {
		return &fenced
	}
	return nil
}

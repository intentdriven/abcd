package sessionlink

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/intentdriven/abcd/internal/core/jsonstrict"
	"github.com/intentdriven/abcd/internal/fsutil"
)

// DefaultDeadline is how long a command inside waits when it names no time:
// short of the two minutes after which a host ends a shell command by default,
// so the command is still there to say that it does not know.
const DefaultDeadline = 90 * time.Second

const (
	pollEvery = 100 * time.Millisecond
	// lockWait bounds the wait for another command inside to take its number.
	lockWait = 10 * time.Second
)

var (
	// ErrUnknownOutcome is a request sent and not answered: it may have been
	// done, may yet be done, and only the records can show.
	ErrUnknownOutcome = errors.New("the outcome of the request is unknown")
	// ErrCeiling is a request not sent, the session having made all it may.
	ErrCeiling = errors.New("the session has used all the requests it may make")
	// ErrBadReply is a reply file abcd did not write as it stands.
	ErrBadReply = errors.New("the reply is not one abcd wrote")
)

// UnknownError is the ErrUnknownOutcome of one request. Its number can be
// awaited again, for the reply that came too late.
type UnknownError struct {
	Number int
	Cause  error // why the wait ended: nil at the deadline
}

func (e *UnknownError) Error() string {
	msg := fmt.Sprintf("request %d: %v", e.Number, ErrUnknownOutcome)
	if e.Cause != nil {
		msg += ": " + e.Cause.Error()
	}
	return msg
}

func (e *UnknownError) Unwrap() []error {
	if e.Cause == nil {
		return []error{ErrUnknownOutcome}
	}
	return []error{ErrUnknownOutcome, e.Cause}
}

// Client is the inside end of a link.
type Client struct {
	requests, replies *os.Root
	ceiling           int
	now               func() time.Time
	wait              func(context.Context, time.Duration) error
	poll              time.Duration
}

// dial opens the link folder from inside.
func dial(dir string) (*Client, error) {
	c := &Client{now: time.Now, wait: sleep, poll: pollEvery}
	var err error
	if c.requests, err = fsutil.OpenRealDirIn(dir, requestsDir); err != nil {
		return nil, err
	}
	if c.replies, err = fsutil.OpenRealDirIn(dir, repliesDir); err != nil {
		_ = c.Close()
		return nil, err
	}
	var said limits
	data, err := readFile(c.replies, limitsName, MaxReplyBytes)
	if err == nil {
		err = jsonstrict.Decode(data, &said)
	}
	if err != nil {
		_ = c.Close()
		return nil, fmt.Errorf("sessionlink: the link does not say its ceiling: %w", err)
	}
	c.ceiling = said.Ceiling
	return c, nil
}

func sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

// Close releases the client.
func (c *Client) Close() error {
	var err error
	for _, root := range []*os.Root{c.requests, c.replies} {
		if root != nil {
			err = errors.Join(err, root.Close())
		}
	}
	return err
}

// Send publishes a request under the next number and waits for its reply, at
// most within (DefaultDeadline when within is not above zero). r.Number is not
// read. A refusal or failure abcd answers is a Reply, not an error; an error
// that is not an ErrUnknownOutcome means nothing was sent.
func (c *Client) Send(ctx context.Context, r Request, within time.Duration) (Reply, error) {
	r.Number = 0
	data, err := encodeRequest(r)
	if err != nil {
		return Reply{}, err
	}
	number, err := c.publish(ctx, data)
	if err != nil {
		return Reply{}, err
	}
	return c.Await(ctx, number, within)
}

// publish moves data into place under the number after the highest in use. The
// lock keeps the commands of one session from taking a number twice.
func (c *Client) publish(ctx context.Context, data []byte) (number int, err error) {
	err = fsutil.WithFileLockIn(c.requests, lockName, lockWait, func() error {
		if err := ctx.Err(); err != nil {
			return err
		}
		for _, root := range []*os.Root{c.requests, c.replies} {
			names, err := listNames(root)
			if err != nil {
				return err
			}
			for _, name := range names {
				if m := numberedRe.FindStringSubmatch(name); m != nil {
					n, _ := strconv.Atoi(m[1])
					number = max(number, n)
				}
			}
		}
		number++
		if number > c.ceiling {
			return ErrCeiling
		}
		return fsutil.WriteRebuildableInRoot(c.requests, fileName(number), data, 0o600)
	})
	return number, err
}

// Await waits for the reply of a number already sent, the same one however
// often it is asked.
func (c *Client) Await(ctx context.Context, number int, within time.Duration) (Reply, error) {
	if number < 1 || number > c.ceiling {
		return Reply{}, fmt.Errorf("sessionlink: no request has the number %d", number)
	}
	if within <= 0 {
		within = DefaultDeadline
	}
	deadline := c.now().Add(within)
	for {
		reply, err := c.read(number)
		switch {
		case err == nil:
			return reply, nil
		case !errors.Is(err, os.ErrNotExist):
			return Reply{}, &UnknownError{Number: number, Cause: err}
		}
		left := deadline.Sub(c.now())
		if left <= 0 {
			return Reply{}, &UnknownError{Number: number}
		}
		if err := c.wait(ctx, min(c.poll, left)); err != nil {
			return Reply{}, &UnknownError{Number: number, Cause: err}
		}
	}
}

// read is the reply of number as it stands: os.ErrNotExist until there is one.
func (c *Client) read(number int) (Reply, error) {
	data, err := readFile(c.replies, fileName(number), MaxReplyBytes)
	if errors.Is(err, os.ErrNotExist) {
		return Reply{}, err
	}
	var reply Reply
	if err == nil {
		err = jsonstrict.Decode(data, &reply)
	}
	if err == nil && (reply.Number != number || reply.Outcome != Done && reply.Outcome != Refused && reply.Outcome != Failed) {
		err = errors.New("its number or outcome is not the one awaited")
	}
	if err != nil {
		return Reply{}, fmt.Errorf("%w: %w", ErrBadReply, err)
	}
	return reply, nil
}

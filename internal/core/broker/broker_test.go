package broker

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPublishFanOut(t *testing.T) {
	t.Parallel()

	instance := New[string]()
	defer instance.Shutdown()

	first := instance.Subscribe(context.Background())
	second := instance.Subscribe(context.Background())

	instance.Publish("hello")

	require.Eventually(t, func() bool {
		return assert.Equal(t, "hello", <-first)
	}, time.Second, time.Millisecond)
	require.Eventually(t, func() bool {
		return assert.Equal(t, "hello", <-second)
	}, time.Second, time.Millisecond)
}

func TestPublishDropsOnFullBuffer(t *testing.T) {
	t.Parallel()

	instance := New[int]()
	defer instance.Shutdown()

	sub := instance.Subscribe(context.Background())

	for value := range subscriberBufferSize * 2 {
		instance.Publish(value)
	}

	for expected := range subscriberBufferSize {
		select {
		case got := <-sub:
			assert.Equal(t, expected, got)
		default:
			t.Fatalf("expected value %d in the buffer", expected)
		}
	}

	select {
	case got := <-sub:
		assert.Fail(t, "the buffer must hold exactly subscriberBufferSize values, got %d beyond them", got)
	default:
	}
}

func TestUnsubscribeCancelsContext(t *testing.T) {
	t.Parallel()

	instance := New[int]()
	defer instance.Shutdown()

	subscribeContext, cancel := context.WithCancel(context.Background())
	sub := instance.Subscribe(subscribeContext)

	cancel()

	require.Eventually(t, func() bool {
		select {
		case <-sub:
			return true
		default:
			return false
		}
	}, time.Second, time.Millisecond, "the subscriber channel must close once its context is cancelled")

	instance.Publish(1)
}

func TestPublishAfterShutdownIsNoOp(t *testing.T) {
	t.Parallel()

	instance := New[int]()
	sub := instance.Subscribe(context.Background())

	instance.Shutdown()

	assert.NotPanics(t, func() { instance.Publish(1) })

	select {
	case <-sub:
	default:
		t.Fatal("shutdown must close every subscriber channel")
	}
}

func TestSubscribeAfterShutdownReturnsClosedChannel(t *testing.T) {
	t.Parallel()

	instance := New[int]()
	instance.Shutdown()

	sub := instance.Subscribe(context.Background())

	select {
	case _, open := <-sub:
		assert.False(t, open, "a subscriber after shutdown must receive an immediately closed channel")
	default:
		t.Fatal("the returned channel must be closed, not empty and open")
	}
}

func TestShutdownIsIdempotent(t *testing.T) {
	t.Parallel()

	instance := New[int]()

	instance.Shutdown()
	instance.Shutdown()
}

func TestShutdownWinsOverPendingContextCancel(t *testing.T) {
	t.Parallel()

	instance := New[int]()

	subscribeContext, cancel := context.WithCancel(context.Background())
	sub := instance.Subscribe(subscribeContext)

	instance.Shutdown()

	select {
	case _, open := <-sub:
		assert.False(t, open, "shutdown must have closed the channel regardless of the pending context cancel")
	default:
		t.Fatal("the channel must be closed after shutdown")
	}

	cancel()
}

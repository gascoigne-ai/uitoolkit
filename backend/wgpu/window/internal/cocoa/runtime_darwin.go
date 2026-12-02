//go:build darwin && (amd64 || arm64)

package cocoa

import (
	"fmt"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// The structs of Foundation the messages take and give.
type point struct{ X, Y float64 }

type size struct{ Width, Height float64 }

type rect struct {
	Origin point
	Size   size
}

type stringRange struct{ Location, Length uint64 }

// notFound is NSNotFound, NSIntegerMax.
const notFound = 1<<63 - 1

// The functions of C this package calls, bound once.
var (
	poolPush      func() uintptr
	poolPop       func(pool uintptr)
	pthreadMainNP func() int32
)

// bindSystem binds what needs no framework: the autorelease pools of libobjc and
// pthread_main_np of libSystem.
var bindSystem = sync.OnceValue(func() error {
	return bind(map[string]map[any]string{
		"/usr/lib/libobjc.A.dylib": {
			&poolPush: "objc_autoreleasePoolPush", &poolPop: "objc_autoreleasePoolPop",
		},
		"/usr/lib/libSystem.B.dylib": {&pthreadMainNP: "pthread_main_np"},
	})
})

func bind(libraries map[string]map[any]string) error {
	for path, functions := range libraries {
		library, err := purego.Dlopen(path, purego.RTLD_GLOBAL|purego.RTLD_NOW)
		if err != nil {
			return fmt.Errorf("load %s: %w", path, err)
		}
		for function, name := range functions {
			symbol, err := purego.Dlsym(library, name)
			if err != nil {
				return fmt.Errorf("find %s in %s: %w", name, path, err)
			}
			purego.RegisterFunc(function, symbol)
		}
	}
	return nil
}

// loadFrameworks loads the frameworks whose classes this package uses.
var loadFrameworks = sync.OnceValue(func() error {
	for _, name := range []string{"Foundation", "AppKit", "QuartzCore"} {
		path := "/System/Library/Frameworks/" + name + ".framework/" + name
		if _, err := purego.Dlopen(path, purego.RTLD_GLOBAL|purego.RTLD_NOW); err != nil {
			return fmt.Errorf("load %s: %w", path, err)
		}
	}
	return nil
})

// OnMainThread reports whether the caller runs on the main thread of the
// process, the only one AppKit is used from.
func OnMainThread() bool { return bindSystem() == nil && pthreadMainNP() == 1 }

// Pool runs run in an autorelease pool of its own.
func Pool(run func()) {
	if bindSystem() != nil {
		run()
		return
	}
	pool := poolPush()
	defer poolPop(pool)
	run()
}

// turnPool is the autorelease pool of the turn of the loop that is running and
// the window whose poll started it, zero when there is none. Pools are a stack
// of the one thread, so there is one for the process, whatever windows it has.
//
// Draining a pool drains every newer one. So only a poll, which no Pool of this
// package surrounds, and the window that started it end the pool of a turn.
var turnPool struct {
	pool  uintptr
	owner *Window
}

// endTurnPool drains the pool of the turn.
func endTurnPool() {
	if turnPool.pool != 0 {
		poolPop(turnPool.pool)
		turnPool.pool, turnPool.owner = 0, nil
	}
}

// selectors caches the selectors by name: registering one takes a lock of the
// runtime.
var selectors sync.Map

func selector(name string) objc.SEL {
	if found, ok := selectors.Load(name); ok {
		return found.(objc.SEL)
	}
	registered := objc.RegisterName(name)
	selectors.Store(name, registered)
	return registered
}

// send sends the message name to receiver and returns what an object, a pointer
// or a whole number comes back as.
func send(receiver objc.ID, name string, args ...any) objc.ID {
	return receiver.Send(selector(name), args...)
}

// ask sends the message name to receiver and returns a result of another kind.
func ask[T any](receiver objc.ID, name string, args ...any) T {
	return objc.Send[T](receiver, selector(name), args...)
}

func class(name string) objc.ID { return objc.ID(objc.GetClass(name)) }

// alloc makes an object of the class name that is still to be initialized.
func alloc(name string) objc.ID { return send(class(name), "alloc") }

// nsString is an autoreleased NSString of value, which is valid UTF-8 with no
// NUL.
func nsString(value string) objc.ID { return send(class("NSString"), "stringWithUTF8String:", value) }

// goString is the text of an NSString, empty for nil.
func goString(value objc.ID) string {
	if value == 0 {
		return ""
	}
	return ask[string](value, "UTF8String")
}

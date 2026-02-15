package lock

import (
	"fmt"

	"6.5840/kvsrv1/rpc"
	kvtest "6.5840/kvtest1"
)

type Lock struct {
	// IKVClerk is a go interface for k/v clerks: the interface hides
	// the specific Clerk type of ck but promises that ck supports
	// Put and Get.  The tester passes the clerk in when calling
	// MakeLock().
	ck kvtest.IKVClerk
	// You may add code here
	key string
	id  string
}

// The tester calls MakeLock() and passes in a k/v clerk; your code can
// perform a Put or Get by calling lk.ck.Put() or lk.ck.Get().
//
// Use l as the key to store the "lock state" (you would have to decide
// precisely what the lock state is).
func MakeLock(ck kvtest.IKVClerk, l string) *Lock {
	lk := &Lock{ck: ck, key: l}
	lk.id = fmt.Sprintf("%p", lk)
	return lk
}

func (lk *Lock) Acquire() {
	for {
		val, ver, err := lk.ck.Get(lk.key)
		if err != rpc.OK && err != rpc.ErrNoKey {
			continue
		}
		if err == rpc.OK && val == lk.id {
			return
		}
		if err == rpc.ErrNoKey || val == "" {
			res := lk.ck.Put(lk.key, lk.id, ver)
			if res == rpc.OK {
				return
			}
			if res == rpc.ErrMaybe {
				v2, _, e2 := lk.ck.Get(lk.key)
				if e2 == rpc.OK && v2 == lk.id {
					return
				}
			}
		}
	}
}

func (lk *Lock) Release() {
	for {
		val, ver, err := lk.ck.Get(lk.key)
		if err == rpc.ErrNoKey || val == "" {
			return
		}
		if err != rpc.OK {
			continue
		}
		if val != lk.id {
			return
		}
		res := lk.ck.Put(lk.key, "", ver)
		if res == rpc.OK {
			return
		}
		if res == rpc.ErrMaybe {
			v2, _, e2 := lk.ck.Get(lk.key)
			if e2 == rpc.ErrNoKey || v2 == "" {
				return
			}
		}
	}
}

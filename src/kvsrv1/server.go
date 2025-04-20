package kvsrv

import (
	"log"
	"sync"

	"6.5840/kvsrv1/rpc"
	"6.5840/labrpc"
	"6.5840/tester1"
)

const Debug = true

func DPrintf(format string, a ...interface{}) (n int, err error) {
	if Debug {
		log.Printf(format, a...)
	}
	return
}

type KVServer struct {
	mu sync.Mutex

	// Your definitions here.
	kvStore    map[string]string
	versionMap map[string]rpc.Tversion
}

func MakeKVServer() *KVServer {
	kv := &KVServer{}
	// Your code here.
	kv.kvStore = make(map[string]string)
	kv.versionMap = make(map[string]rpc.Tversion)
	return kv
}

// Get returns the value and version for args.Key, if args.Key
// exists. Otherwise, Get returns ErrNoKey.
func (kv *KVServer) Get(args *rpc.GetArgs, reply *rpc.GetReply) {
	// Your code here.
	kv.mu.Lock()
	for {
		if _, ok := kv.versionMap[args.Key]; !ok {
			DPrintf("KVServer.Get: no version for key %v", args.Key)
			reply.Err = rpc.ErrNoKey
			break
		}
		reply.Value = kv.kvStore[args.Key]
		reply.Version = kv.versionMap[args.Key]
		reply.Err = rpc.OK
		break
	}
	kv.mu.Unlock()
}

// Update the value for a key if args.Version matches the version of
// the key on the server. If versions don't match, return ErrVersion.
// If the key doesn't exist, Put installs the value if the
// args.Version is 0, and returns ErrNoKey otherwise.
func (kv *KVServer) Put(args *rpc.PutArgs, reply *rpc.PutReply) {
	// Your code here.
	kv.mu.Lock()
	for {
		if _, ok := kv.versionMap[args.Key]; !ok {
			if args.Version != 0 {
				DPrintf("KVServer.Put: key %v not exist and input version %v is not 0", args.Key, args.Version)
				reply.Err = rpc.ErrNoKey
				break
			}
			DPrintf("KVServer.Put: no version for key %v, put new version 0, val %v", args.Key, args.Value)
			kv.kvStore[args.Key] = args.Value
			kv.versionMap[args.Key] = 1
			reply.Err = rpc.OK
			break
		}
		version := kv.versionMap[args.Key]
		if version != args.Version {
			DPrintf("KVServer.Put: wrong version for key %v, put version %v, current version %v", args.Key,
				args.Version, version)
			reply.Err = rpc.ErrVersion
			break
		}
		kv.kvStore[args.Key] = args.Value
		kv.versionMap[args.Key]++
		reply.Err = rpc.OK
		break
	}
	kv.mu.Unlock()
}

// You can ignore Kill() for this lab
func (kv *KVServer) Kill() {
}

// You can ignore all arguments; they are for replicated KVservers
func StartKVServer(ends []*labrpc.ClientEnd, gid tester.Tgid, srv int, persister *tester.Persister) []tester.IService {
	kv := MakeKVServer()
	return []tester.IService{kv}
}

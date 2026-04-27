package raft

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

type NodeState string

const (
	Follower  NodeState = "follower"
	Candidate NodeState = "candidate"
	Leader    NodeState = "leader"
)

type LogEntry struct {
	Term    int
	Index   int
	Command interface{}
}

type RaftNode struct {
	id           string
	peers        []string
	state        NodeState
	currentTerm  int
	votedFor     string
	log          []LogEntry
	commitIndex  int
	lastApplied  int
	nextIndex    map[string]int
	matchIndex   map[string]int
	leaderID     string

	electionTimeout  time.Duration
	heartbeatTimeout time.Duration
	lastHeartbeat    time.Time
	voteCount        int

	mu sync.RWMutex

	applyCh     chan ApplyMsg
	shutdownCh  chan struct{}
	httpServer  *http.Server
	httpAddr    string

	stateMachine StateMachine
}

type ApplyMsg struct {
	CommandValid bool
	Command      interface{}
	CommandIndex int
}

type StateMachine interface {
	Apply(command interface{}) error
	Get(key string) (interface{}, bool)
	Set(key string, value interface{})
}

type MemoryStateMachine struct {
	data map[string]interface{}
	mu   sync.RWMutex
}

func NewMemoryStateMachine() *MemoryStateMachine {
	return &MemoryStateMachine{
		data: make(map[string]interface{}),
	}
}

func (m *MemoryStateMachine) Apply(command interface{}) error {
	if cmd, ok := command.(map[string]interface{}); ok {
		if action, ok := cmd["action"].(string); ok {
			switch action {
			case "set":
				key := cmd["key"].(string)
				value := cmd["value"]
				m.Set(key, value)
			}
		}
	}
	return nil
}

func (m *MemoryStateMachine) Get(key string) (interface{}, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	val, ok := m.data[key]
	return val, ok
}

func (m *MemoryStateMachine) Set(key string, value interface{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[key] = value
}

type RequestVoteArgs struct {
	Term         int
	CandidateID  string
	LastLogIndex int
	LastLogTerm  int
}

type RequestVoteReply struct {
	Term        int
	VoteGranted bool
}

type AppendEntriesArgs struct {
	Term         int
	LeaderID     string
	PrevLogIndex int
	PrevLogTerm  int
	Entries      []LogEntry
	LeaderCommit int
}

type AppendEntriesReply struct {
	Term    int
	Success bool
}

func NewRaftNode(id string, peers []string, httpAddr string, stateMachine StateMachine) *RaftNode {
	if stateMachine == nil {
		stateMachine = NewMemoryStateMachine()
	}

	r := &RaftNode{
		id:               id,
		peers:            peers,
		state:            Follower,
		currentTerm:      0,
		votedFor:         "",
		log:              []LogEntry{},
		commitIndex:      -1,
		lastApplied:      -1,
		nextIndex:        make(map[string]int),
		matchIndex:       make(map[string]int),
		electionTimeout:  time.Duration(150+rand.Intn(150)) * time.Millisecond,
		heartbeatTimeout: 50 * time.Millisecond,
		lastHeartbeat:    time.Now(),
		applyCh:          make(chan ApplyMsg, 100),
		shutdownCh:       make(chan struct{}),
		httpAddr:         httpAddr,
		stateMachine:     stateMachine,
	}

	for _, peer := range peers {
		r.nextIndex[peer] = len(r.log)
		r.matchIndex[peer] = -1
	}

	return r
}

func (r *RaftNode) Start() {
	go r.runElectionTimer()
	go r.applyLogs()
	r.startHTTPServer()
}

func (r *RaftNode) Stop() {
	close(r.shutdownCh)
	if r.httpServer != nil {
		r.httpServer.Close()
	}
}

func (r *RaftNode) runElectionTimer() {
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-r.shutdownCh:
			return
		case <-ticker.C:
			r.mu.RLock()
			state := r.state
			lastHeartbeat := r.lastHeartbeat
			electionTimeout := r.electionTimeout
			r.mu.RUnlock()

			if state != Leader && time.Since(lastHeartbeat) > electionTimeout {
				r.startElection()
			}
		}
	}
}

func (r *RaftNode) startElection() {
	r.mu.Lock()

	r.state = Candidate
	r.currentTerm++
	r.votedFor = r.id
	r.voteCount = 1
	r.lastHeartbeat = time.Now()

	currentTerm := r.currentTerm
	lastLogIndex := len(r.log) - 1
	lastLogTerm := 0
	if lastLogIndex >= 0 {
		lastLogTerm = r.log[lastLogIndex].Term
	}

	r.mu.Unlock()

	for _, peer := range r.peers {
		if peer == r.id {
			continue
		}

		go func(peer string) {
			args := &RequestVoteArgs{
				Term:         currentTerm,
				CandidateID:  r.id,
				LastLogIndex: lastLogIndex,
				LastLogTerm:  lastLogTerm,
			}

			reply, err := r.sendRequestVote(peer, args)
			if err != nil {
				return
			}

			r.mu.Lock()
			defer r.mu.Unlock()

			if reply.Term > r.currentTerm {
				r.currentTerm = reply.Term
				r.state = Follower
				r.votedFor = ""
				return
			}

			if r.state != Candidate || r.currentTerm != currentTerm {
				return
			}

			if reply.VoteGranted {
				r.voteCount++
				if r.voteCount > len(r.peers)/2 {
					r.becomeLeader()
				}
			}
		}(peer)
	}
}

func (r *RaftNode) becomeLeader() {
	r.state = Leader
	r.leaderID = r.id

	for _, peer := range r.peers {
		r.nextIndex[peer] = len(r.log)
		r.matchIndex[peer] = -1
	}

	go r.sendHeartbeats()
}

func (r *RaftNode) sendHeartbeats() {
	ticker := time.NewTicker(r.heartbeatTimeout)
	defer ticker.Stop()

	for {
		select {
		case <-r.shutdownCh:
			return
		case <-ticker.C:
			r.mu.RLock()
			if r.state != Leader {
				r.mu.RUnlock()
				return
			}
			r.mu.RUnlock()

			r.sendAppendEntries()
		}
	}
}

func (r *RaftNode) sendAppendEntries() {
	r.mu.Lock()
	currentTerm := r.currentTerm
	leaderID := r.id
	leaderCommit := r.commitIndex
	r.mu.Unlock()

	for _, peer := range r.peers {
		if peer == r.id {
			continue
		}

		go func(peer string) {
			r.mu.Lock()
			prevLogIndex := r.nextIndex[peer] - 1
			prevLogTerm := 0
			if prevLogIndex >= 0 && prevLogIndex < len(r.log) {
				prevLogTerm = r.log[prevLogIndex].Term
			}

			var entries []LogEntry
			if r.nextIndex[peer] < len(r.log) {
				entries = r.log[r.nextIndex[peer]:]
			}
			r.mu.Unlock()

			args := &AppendEntriesArgs{
				Term:         currentTerm,
				LeaderID:     leaderID,
				PrevLogIndex: prevLogIndex,
				PrevLogTerm:  prevLogTerm,
				Entries:      entries,
				LeaderCommit: leaderCommit,
			}

			reply, err := r.sendAppendEntriesRPC(peer, args)
			if err != nil {
				return
			}

			r.mu.Lock()
			defer r.mu.Unlock()

			if reply.Term > r.currentTerm {
				r.currentTerm = reply.Term
				r.state = Follower
				r.votedFor = ""
				return
			}

			if r.state != Leader || r.currentTerm != currentTerm {
				return
			}

			if reply.Success {
				r.nextIndex[peer] = prevLogIndex + len(entries) + 1
				r.matchIndex[peer] = prevLogIndex + len(entries)
				r.updateCommitIndex()
			} else {
				r.nextIndex[peer]--
			}
		}(peer)
	}
}

func (r *RaftNode) updateCommitIndex() {
	for N := r.commitIndex + 1; N < len(r.log); N++ {
		if r.log[N].Term == r.currentTerm {
			matchCount := 1
			for _, peer := range r.peers {
				if peer != r.id && r.matchIndex[peer] >= N {
					matchCount++
				}
			}
			if matchCount > len(r.peers)/2 {
				r.commitIndex = N
			}
		}
	}
}

func (r *RaftNode) applyLogs() {
	for {
		select {
		case <-r.shutdownCh:
			return
		default:
			r.mu.Lock()
			if r.lastApplied < r.commitIndex {
				r.lastApplied++
				entry := r.log[r.lastApplied]
				r.mu.Unlock()

				msg := ApplyMsg{
					CommandValid: true,
					Command:      entry.Command,
					CommandIndex: entry.Index,
				}

				r.stateMachine.Apply(entry.Command)

				select {
				case r.applyCh <- msg:
				case <-r.shutdownCh:
					return
				}
			} else {
				r.mu.Unlock()
				time.Sleep(10 * time.Millisecond)
			}
		}
	}
}

func (r *RaftNode) RequestVote(args *RequestVoteArgs, reply *RequestVoteReply) {
	r.mu.Lock()
	defer r.mu.Unlock()

	reply.Term = r.currentTerm
	reply.VoteGranted = false

	if args.Term < r.currentTerm {
		return
	}

	if args.Term > r.currentTerm {
		r.currentTerm = args.Term
		r.state = Follower
		r.votedFor = ""
	}

	lastLogIndex := len(r.log) - 1
	lastLogTerm := 0
	if lastLogIndex >= 0 {
		lastLogTerm = r.log[lastLogIndex].Term
	}

	logIsUpToDate := args.LastLogTerm > lastLogTerm ||
		(args.LastLogTerm == lastLogTerm && args.LastLogIndex >= lastLogIndex)

	if (r.votedFor == "" || r.votedFor == args.CandidateID) && logIsUpToDate {
		reply.VoteGranted = true
		r.votedFor = args.CandidateID
		r.lastHeartbeat = time.Now()
	}
}

func (r *RaftNode) AppendEntries(args *AppendEntriesArgs, reply *AppendEntriesReply) {
	r.mu.Lock()
	defer r.mu.Unlock()

	reply.Term = r.currentTerm
	reply.Success = false

	if args.Term < r.currentTerm {
		return
	}

	r.lastHeartbeat = time.Now()

	if args.Term > r.currentTerm {
		r.currentTerm = args.Term
		r.votedFor = ""
	}

	if r.state == Candidate {
		r.state = Follower
	}

	r.leaderID = args.LeaderID

	if args.PrevLogIndex >= len(r.log) {
		return
	}

	if args.PrevLogIndex >= 0 && r.log[args.PrevLogIndex].Term != args.PrevLogTerm {
		return
	}

	reply.Success = true

	if len(args.Entries) > 0 {
		logIndex := args.PrevLogIndex + 1
		for i, entry := range args.Entries {
			if logIndex+i < len(r.log) {
				if r.log[logIndex+i].Term != entry.Term {
					r.log = r.log[:logIndex+i]
					break
				}
			} else {
				break
			}
		}

		for i, entry := range args.Entries {
			if logIndex+i >= len(r.log) {
				r.log = append(r.log, entry)
			}
		}
	}

	if args.LeaderCommit > r.commitIndex {
		if args.LeaderCommit < len(r.log)-1 {
			r.commitIndex = args.LeaderCommit
		} else {
			r.commitIndex = len(r.log) - 1
		}
	}
}

func (r *RaftNode) sendRequestVote(peer string, args *RequestVoteArgs) (*RequestVoteReply, error) {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	if err := enc.Encode(args); err != nil {
		return nil, err
	}

	resp, err := http.Post("http://"+peer+"/raft/vote", "application/octet-stream", &buf)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var reply RequestVoteReply
	dec := gob.NewDecoder(resp.Body)
	if err := dec.Decode(&reply); err != nil {
		return nil, err
	}

	return &reply, nil
}

func (r *RaftNode) sendAppendEntriesRPC(peer string, args *AppendEntriesArgs) (*AppendEntriesReply, error) {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	if err := enc.Encode(args); err != nil {
		return nil, err
	}

	resp, err := http.Post("http://"+peer+"/raft/append", "application/octet-stream", &buf)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var reply AppendEntriesReply
	dec := gob.NewDecoder(resp.Body)
	if err := dec.Decode(&reply); err != nil {
		return nil, err
	}

	return &reply, nil
}

func (r *RaftNode) startHTTPServer() {
	mux := http.NewServeMux()

	mux.HandleFunc("/raft/vote", func(w http.ResponseWriter, req *http.Request) {
		var args RequestVoteArgs
		dec := gob.NewDecoder(req.Body)
		if err := dec.Decode(&args); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		var reply RequestVoteReply
		r.RequestVote(&args, &reply)

		enc := gob.NewEncoder(w)
		enc.Encode(&reply)
	})

	mux.HandleFunc("/raft/append", func(w http.ResponseWriter, req *http.Request) {
		var args AppendEntriesArgs
		dec := gob.NewDecoder(req.Body)
		if err := dec.Decode(&args); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		var reply AppendEntriesReply
		r.AppendEntries(&args, &reply)

		enc := gob.NewEncoder(w)
		enc.Encode(&reply)
	})

	mux.HandleFunc("/raft/status", func(w http.ResponseWriter, req *http.Request) {
		r.mu.RLock()
		status := map[string]interface{}{
			"id":           r.id,
			"state":        r.state,
			"currentTerm":  r.currentTerm,
			"commitIndex":  r.commitIndex,
			"lastApplied":  r.lastApplied,
			"leaderID":     r.leaderID,
			"logLength":    len(r.log),
		}
		r.mu.RUnlock()

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"id":"%s","state":"%s","currentTerm":%d,"commitIndex":%d,"lastApplied":%d,"leaderID":"%s","logLength":%d}`,
			status["id"], status["state"], status["currentTerm"], status["commitIndex"],
			status["lastApplied"], status["leaderID"], status["logLength"])
	})

	r.httpServer = &http.Server{
		Addr:    r.httpAddr,
		Handler: mux,
	}

	go func() {
		r.httpServer.ListenAndServe()
	}()
}

func (r *RaftNode) Propose(command interface{}) (int, int, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.state != Leader {
		return -1, -1, false
	}

	entry := LogEntry{
		Term:    r.currentTerm,
		Index:   len(r.log),
		Command: command,
	}
	r.log = append(r.log, entry)

	return entry.Index, entry.Term, true
}

func (r *RaftNode) GetState() (int, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.currentTerm, r.state == Leader
}

func (r *RaftNode) GetApplyCh() <-chan ApplyMsg {
	return r.applyCh
}

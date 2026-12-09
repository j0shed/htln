package hotline

import (
	"crypto/rand"
	"slices"
	"sync"
)

type PrivateChat struct {
	Subject    string
	ClientConn map[[2]byte]*ClientConn
}

type ChatID [4]byte

type ChatManager interface {
	New(cc *ClientConn) ChatID
	GetSubject(id ChatID) string
	// Join adds cc to the chat and reports whether the chat exists.
	Join(id ChatID, cc *ClientConn) bool
	Leave(id ChatID, clientID [2]byte)
	// LeaveAll removes clientID from every chat it is a member of,
	// destroying chats that become empty, and returns the chat IDs
	// the client was a member of.
	LeaveAll(clientID [2]byte) []ChatID
	SetSubject(id ChatID, subject string)
	Members(id ChatID) []*ClientConn
}

type MemChatManager struct {
	chats map[ChatID]*PrivateChat

	mu sync.Mutex
}

func NewMemChatManager() *MemChatManager {
	return &MemChatManager{
		chats: make(map[ChatID]*PrivateChat),
	}
}

func (cm *MemChatManager) New(cc *ClientConn) ChatID {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	var randID [4]byte
	_, _ = rand.Read(randID[:])

	cm.chats[randID] = &PrivateChat{ClientConn: make(map[[2]byte]*ClientConn)}

	cm.chats[randID].ClientConn[cc.ID] = cc

	return randID
}

func (cm *MemChatManager) Join(id ChatID, cc *ClientConn) bool {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	chat, ok := cm.chats[id]
	if !ok {
		return false
	}
	chat.ClientConn[cc.ID] = cc
	return true
}

func (cm *MemChatManager) Leave(id ChatID, clientID [2]byte) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	privChat, ok := cm.chats[id]
	if !ok {
		return
	}

	delete(privChat.ClientConn, clientID)

	// An empty chat is destroyed rather than left to accumulate.
	if len(privChat.ClientConn) == 0 {
		delete(cm.chats, id)
	}
}

// LeaveAll removes clientID from every chat it is a member of, destroying
// chats that become empty, and returns the chat IDs the client was in.
func (cm *MemChatManager) LeaveAll(clientID [2]byte) []ChatID {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	var left []ChatID
	for id, chat := range cm.chats {
		if _, ok := chat.ClientConn[clientID]; !ok {
			continue
		}
		delete(chat.ClientConn, clientID)
		left = append(left, id)
		if len(chat.ClientConn) == 0 {
			delete(cm.chats, id)
		}
	}
	return left
}

func (cm *MemChatManager) GetSubject(id ChatID) string {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	chat, ok := cm.chats[id]
	if !ok {
		return ""
	}
	return chat.Subject
}

func (cm *MemChatManager) Members(id ChatID) []*ClientConn {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	chat, ok := cm.chats[id]
	if !ok {
		return nil
	}

	var members []*ClientConn
	for _, cc := range chat.ClientConn {
		members = append(members, cc)
	}

	slices.SortFunc(members, clientConnSortFunc)

	return members
}

func (cm *MemChatManager) SetSubject(id ChatID, subject string) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	chat, ok := cm.chats[id]
	if !ok {
		return
	}

	chat.Subject = subject
}

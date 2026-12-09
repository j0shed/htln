package hotline

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMemChatManager(t *testing.T) {
	cc1 := &ClientConn{ID: [2]byte{1}}
	cc2 := &ClientConn{ID: [2]byte{2}}

	cm := NewMemChatManager()

	// Create a new chat with cc1 as initial member.
	randChatID := cm.New(cc1)
	assert.Equalf(t, []*ClientConn{cc1}, cm.Members(randChatID), "Initial ChatMembers")

	// Second client joins.
	cm.Join(randChatID, cc2)
	assert.Equalf(t, []*ClientConn{cc1, cc2}, cm.Members(randChatID), "ChatMembers")

	// Initial subject is blank.
	assert.Equalf(t, "", cm.GetSubject(randChatID), "ChatMembers")

	// Update subject.
	cm.SetSubject(randChatID, "test")
	assert.Equalf(t, "test", cm.GetSubject(randChatID), "ChatMembers")

	// Second client leaves.
	cm.Leave(randChatID, cc2.ID)
	assert.Equalf(t, []*ClientConn{cc1}, cm.Members(randChatID), "ChatMembers")

	//
	//type fields struct {
	//	chats map[ChatID]*PrivateChat
	//}
	//type args struct {
	//	cc *ClientConn
	//}
	//tests := []struct {
	//	name   string
	//	fields fields
	//	args   args
	//	want   ChatID
	//}{
	//	{
	//		name: "creates new chat",
	//		fields: fields{
	//			chats: make(map[ChatID]*PrivateChat),
	//		},
	//		args: args{
	//			cc: &ClientConn{ID: [2]byte{1}},
	//		},
	//		//want: ,
	//	},
	//}
	//for _, tt := range tests {
	//	t.Run(tt.name, func(t *testing.T) {
	//		cm := &MemChatManager{
	//			chats: tt.fields.chats,
	//			mu:    sync.Mutex{},
	//		}
	//
	//		assert.Equalf(t, tt.want, cm.New(tt.args.cc), "New(%v)", tt.args.cc)
	//	})
	//}
}

func TestMemChatManager_JoinUnknownChat(t *testing.T) {
	cm := NewMemChatManager()
	cc := &ClientConn{ID: [2]byte{1}}
	unknown := ChatID{0, 0, 0, 9}

	// Joining a chat that does not exist reports false instead of
	// dereferencing a nil chat, and creates nothing.
	assert.False(t, cm.Join(unknown, cc))
	assert.Empty(t, cm.chats)

	// The other accessors are nil-safe for unknown chats too.
	assert.Nil(t, cm.Members(unknown))
	assert.Equal(t, "", cm.GetSubject(unknown))
	cm.SetSubject(unknown, "nope")
	assert.Empty(t, cm.chats)
}

func TestMemChatManager_LastLeaveDestroysChat(t *testing.T) {
	cc1 := &ClientConn{ID: [2]byte{1}}
	cc2 := &ClientConn{ID: [2]byte{2}}

	cm := NewMemChatManager()
	id := cm.New(cc1)
	cm.Join(id, cc2)

	cm.Leave(id, cc2.ID)
	assert.Len(t, cm.Members(id), 1, "chat survives while a member remains")

	cm.Leave(id, cc1.ID)
	assert.Empty(t, cm.chats, "last leave destroys the chat")
	assert.Nil(t, cm.Members(id))
}

func TestMemChatManager_LeaveAll(t *testing.T) {
	cc1 := &ClientConn{ID: [2]byte{1}}
	cc2 := &ClientConn{ID: [2]byte{2}}
	cc3 := &ClientConn{ID: [2]byte{3}}

	cm := NewMemChatManager()
	id1 := cm.New(cc1)
	cm.Join(id1, cc2)
	id2 := cm.New(cc1)
	cm.Join(id2, cc3)

	left := cm.LeaveAll(cc1.ID)
	assert.ElementsMatch(t, []ChatID{id1, id2}, left)
	assert.Equal(t, []*ClientConn{cc2}, cm.Members(id1))
	assert.Equal(t, []*ClientConn{cc3}, cm.Members(id2))

	// Leaving again finds nothing.
	assert.Empty(t, cm.LeaveAll(cc1.ID))

	// The last member leaving through LeaveAll destroys that chat only.
	cm.LeaveAll(cc2.ID)
	assert.Len(t, cm.chats, 1, "only the emptied chat is destroyed")
	assert.Nil(t, cm.Members(id1))
	assert.Equal(t, []*ClientConn{cc3}, cm.Members(id2))
}

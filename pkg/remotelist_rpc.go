package remotelist

import (
	"errors"
	"fmt"
	"sync"
)

type RemoteList struct {
	mu   sync.Mutex
	list []int
}

// Cria uma nova lista remota vazia.
func NewRemoteList() *RemoteList {
	return &RemoteList{}
}

type CreateArgs struct {
	ListID int
}

type AppendArgs struct {
	ListID int
	Value  int
}

type RemoveArgs struct {
	ListID int
}

type SizeArgs struct {
	ListID int
}

type GetArgs struct {
	ListID int
	Index  int
}

// Cria uma nova lista
func (r *Repository) Create(args CreateArgs, reply *bool) error {
	fmt.Printf("RPC Create: criando lista id=%d\n", args.ListID)
	r.storeMu.Lock()
	defer r.storeMu.Unlock()

	if _, ok := r.lists[args.ListID]; ok {
		*reply = false
		return errors.New("list already exists")
	}

	r.lists[args.ListID] = NewRemoteList()
	*reply = true
	return nil
}

// Adiciona um valor à lista especificada.
func (r *Repository) Append(args AppendArgs, reply *bool) error {
	fmt.Printf("RPC Append: lista=%d adicionando valor=%d\n", args.ListID, args.Value)

	r.storeMu.Lock()
	lst, ok := r.lists[args.ListID]
	if !ok {
		lst = NewRemoteList()
		r.lists[args.ListID] = lst
	}
	r.storeMu.Unlock()

	entry := LogEntry{Op: "append", ListID: args.ListID, Value: args.Value}
	if err := r.writeLogEntry(entry); err != nil {
		return err
	}

	lst.mu.Lock()
	lst.list = append(lst.list, args.Value)
	lst.mu.Unlock()
	*reply = true
	return nil
}

// Remove o último elemento da lista.
func (r *Repository) Remove(args RemoveArgs, reply *int) error {
	fmt.Printf("RPC Remove: lista=%d\n", args.ListID)
	
	r.storeMu.Lock()
	lst, ok := r.lists[args.ListID]
	r.storeMu.Unlock()
	if !ok {
		return errors.New("list not found")
	}

	lst.mu.Lock()
	if len(lst.list) == 0 {
		lst.mu.Unlock()
		return errors.New("empty list")
	}
	val := lst.list[len(lst.list)-1]
	lst.mu.Unlock()

	// Registra a operação de remoção no log
	entry := LogEntry{Op: "remove", ListID: args.ListID, Value: val}
	if err := r.writeLogEntry(entry); err != nil {
		return err
	}

	// agora aplica a remoção em memória
	lst.mu.Lock()
	if len(lst.list) > 0 {
		lst.list = lst.list[:len(lst.list)-1]
	}
	lst.mu.Unlock()
	*reply = val
	return nil
}

// Retorna o tamanho da lista.
func (r *Repository) Size(args SizeArgs, reply *uint32) error {
	fmt.Printf("RPC Size: lista=%d\n", args.ListID)
	r.storeMu.Lock()
	lst, ok := r.lists[args.ListID]
	r.storeMu.Unlock()
	if !ok {
		return errors.New("list not found")
	}
	lst.mu.Lock()

	*reply = uint32(len(lst.list))
	lst.mu.Unlock()
	return nil
}

// Retorna o valor na posição 'Index' da lista.
func (r *Repository) Get(args GetArgs, reply *int) error {
	fmt.Printf("RPC Get: lista=%d índice=%d\n", args.ListID, args.Index)
	r.storeMu.Lock()
	lst, ok := r.lists[args.ListID]
	r.storeMu.Unlock()
	if !ok {
		return errors.New("list not found")
	}
	lst.mu.Lock()
	defer lst.mu.Unlock()
	if args.Index < 0 || args.Index >= len(lst.list) {
		return errors.New("index out of range")
	}
	*reply = lst.list[args.Index]
	return nil
}

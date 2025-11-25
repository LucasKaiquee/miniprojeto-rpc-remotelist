package remotelist

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Repository struct {
	storeMu sync.Mutex
	lists   map[int]*RemoteList

	dataDir      string   // Diretório dos dados
	logPath      string   // Caminho do arquivo de log
	snapshotPath string   // Caminho do arquivo de snapshot
	logFile      *os.File // Arquivo de log aberto

	snapshotInterval  time.Duration // Intervalo entre tentativas de snapshot
	snapshotThreshold int64         // Número mínimo de operações no log para disparar snapshot
}

type LogEntry struct {
	Op     string `json:"op"`
	ListID int    `json:"list_id"`
	Value  int    `json:"value"`
}

type Snapshot struct {
	Lists map[int][]int `json:"lists"`
}

// Cria e inicializa um novo repositório, configurando persistência e snapshots.
func NewRepository() *Repository {
	repo := &Repository{
		lists:             make(map[int]*RemoteList),
		dataDir:           "./data",
		logPath:           filepath.Join("./data", "remotelist.log"),
		snapshotPath:      filepath.Join("./data", "remotelist.snapshot.json"),
		snapshotInterval:  60 * time.Second,
		snapshotThreshold: 20,
	}

	if err := repo.initPersistence(); err != nil {
		fmt.Println("persistence init error:", err)
	}

	// Inicia goroutine para snapshots periódicos
	go repo.snapshotter()
	return repo
}

// Inicializa a persistência.
func (r *Repository) initPersistence() error {
	if err := os.MkdirAll(r.dataDir, 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(r.logPath, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	r.logFile = f

	// Carrega snapshot se existir
	if _, err := os.Stat(r.snapshotPath); err == nil {
		if err := r.loadSnapshot(); err != nil {
			return err
		}
	}

	// Aplica operações do log após o snapshot
	if err := r.replayLog(); err != nil {
		return err
	}
	return nil
}

// Carrega o estado das listas a partir do arquivo de snapshot.
func (r *Repository) loadSnapshot() error {
	f, err := os.Open(r.snapshotPath)
	if err != nil {
		return err
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	var s Snapshot
	if err := dec.Decode(&s); err != nil {
		return err
	}

	r.storeMu.Lock()
	for id, arr := range s.Lists {
		lst := NewRemoteList()
		lst.list = make([]int, len(arr))
		copy(lst.list, arr)
		r.lists[id] = lst
	}
	r.storeMu.Unlock()
	return nil
}

// Aplica todas as operações do log que ocorreram após o último snapshot.
func (r *Repository) replayLog() error {
	f, err := os.Open(r.logPath)
	if err != nil {
		return err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var e LogEntry
		if err := json.Unmarshal(scanner.Bytes(), &e); err != nil {
			continue
		}
		fmt.Printf("Replay: aplicando entrada op=%s lista=%d valor=%d\n", e.Op, e.ListID, e.Value)
		r.applyLogEntry(e)
	}
	return scanner.Err()
}

// Aplica uma operação do log à lista correspondente.
func (r *Repository) applyLogEntry(e LogEntry) {
	fmt.Printf("applyLogEntry: op=%s lista=%d valor=%d\n", e.Op, e.ListID, e.Value)
	r.storeMu.Lock()
	lst, ok := r.lists[e.ListID]
	if !ok {
		lst = NewRemoteList()
		r.lists[e.ListID] = lst
	}
	lst.mu.Lock()
	switch e.Op {
	case "append":
		lst.list = append(lst.list, e.Value)
	case "remove":
		if len(lst.list) > 0 {
			lst.list = lst.list[:len(lst.list)-1]
		}
	}
	lst.mu.Unlock()
	r.storeMu.Unlock()
}

// Escreve uma operação no arquivo de log.
func (r *Repository) writeLogEntry(e LogEntry) error {
	fmt.Printf("writeLogEntry: gravando op=%s lista=%d valor=%d\n", e.Op, e.ListID, e.Value)
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	r.storeMu.Lock()
	defer r.storeMu.Unlock()
	if _, err := r.logFile.Write(append(b, '\n')); err != nil {
		return err
	}
	if err := r.logFile.Sync(); err != nil {
		return err
	}
	return nil
}

// Goroutine que executa snapshots periodicamente.
func (r *Repository) snapshotter() {
	ticker := time.NewTicker(r.snapshotInterval)
	defer ticker.Stop()
	for range ticker.C {
		r.maybeSnapshot()
	}
}

// Realiza o snapshot do estado atual das listas.
func (r *Repository) maybeSnapshot() {
	fcount, err := os.Open(r.logPath)
	if err != nil {
		fmt.Println("maybeSnapshot: não foi possível abrir o log para contagem:", err)
		return
	}
	scanner := bufio.NewScanner(fcount)
	var lines int64
	for scanner.Scan() {
		lines++
	}
	fcount.Close()
	if lines < r.snapshotThreshold {
		fmt.Printf("maybeSnapshot: sem snapshot (linhas_log=%d threshold=%d)\n", lines, r.snapshotThreshold)
		return
	}
	
	r.storeMu.Lock()
	defer r.storeMu.Unlock()

	// Copia o estado das listas para o snapshot
	snap := Snapshot{Lists: make(map[int][]int)}
	for id, lst := range r.lists {
		lst.mu.Lock()
		copyArr := make([]int, len(lst.list))
		copy(copyArr, lst.list)
		lst.mu.Unlock()
		snap.Lists[id] = copyArr
	}

	// Salva snapshot em arquivo temporário
	tmp := r.snapshotPath + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		fmt.Println("snapshot create error:", err)
		return
	}
	enc := json.NewEncoder(f)
	if err := enc.Encode(&snap); err != nil {
		fmt.Println("snapshot encode error:", err)
		f.Close()
		return
	}
	f.Sync()
	f.Close()

	// Renomeia para arquivo final
	if err := os.Rename(tmp, r.snapshotPath); err != nil {
		fmt.Println("snapshot rename error:", err)
		return
	}

	fmt.Printf("maybeSnapshot: snapshot criado listas=%d\n", len(snap.Lists))
	// Fecha e zera o log.
	if err := r.logFile.Close(); err != nil {
		fmt.Println("log close error:", err)
		return
	}
	lf, err := os.OpenFile(r.logPath, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o644)
	if err != nil {
		fmt.Println("log truncate error:", err)
		return
	}
	r.logFile = lf
}

// Package party coordinates two players. The saved game and the two projections
// are deliberately different types. No client, including the host, gets a Game.
package party

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"seventhbell/internal/game"

	_ "github.com/mattn/go-sqlite3"
)

const rules = "night-4"

type store struct {
	db    *sql.DB
	state *game.Game
	// Exact SQLite bytes for the optimistic update. Advance only after COMMIT.
	committed []byte
	mode      string
	shared    bool
}

func openStore(path, mode string, shared, resume bool) (*store, error) {
	if mode != "demo" && mode != "night" {
		return nil, errors.New("Неизвестный маршрут")
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	if !resume {
		f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return nil, fmt.Errorf("отдельное сохранение: %w", e)
		}
		f.Close()
	}
	u := url.URL{Scheme: "file", Path: path}
	db, err := sql.Open("sqlite3", u.String()+"?mode=rw&_busy_timeout=4000&_synchronous=FULL")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &store{db: db, mode: mode, shared: shared}
	if resume {
		err = s.load()
	} else {
		err = s.create()
	}
	if err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}
func (s *store) create() error {
	s.state = game.New(s.mode)
	data, e := json.Marshal(s.state)
	if e != nil {
		return e
	}
	tx, e := s.db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	_, e = tx.Exec(`CREATE TABLE night(id INTEGER PRIMARY KEY CHECK(id=1),rules TEXT NOT NULL,mode TEXT NOT NULL,shared INTEGER NOT NULL,state BLOB NOT NULL);
 CREATE TABLE receipt(seq INTEGER PRIMARY KEY, seat INTEGER, ticket TEXT, action TEXT, target TEXT, UNIQUE(seat,ticket));`)
	if e != nil {
		return e
	}
	if _, e = tx.Exec("INSERT INTO night VALUES(1,?,?,?,?)", rules, s.mode, s.shared, data); e != nil {
		return e
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.committed = data
	return nil
}
func (s *store) load() error {
	var version, mode string
	var shared bool
	var data []byte
	err := s.db.QueryRow("SELECT rules,mode,shared,state FROM night WHERE id=1").Scan(&version, &mode, &shared, &data)
	if err != nil {
		return err
	}
	if version != rules || mode != s.mode || shared != s.shared {
		return errors.New("Сохранение другой редакции или другого режима")
	}
	var g game.Game
	if err = json.Unmarshal(data, &g); err != nil {
		return err
	}
	s.state = &g
	s.committed = data
	return nil
}

var errDisk = errors.New("Запись прервалась. Проверьте свободное место и вернитесь в ночь")
var errConflict = errors.New("Под этим номером уже было другое действие")

// apply executes on a private copy. A crash on either side of COMMIT gives
// either the old state or both the receipt and its effect. Retries don't pay twice.
func (s *store) apply(seat int, c command) error {
	tx, e := s.db.Begin()
	if e != nil {
		return errDisk
	}
	defer tx.Rollback()
	var act, target string
	e = tx.QueryRow("SELECT action,target FROM receipt WHERE seat=? AND ticket=?", seat, c.ID).Scan(&act, &target)
	switch e {
	case nil:
		if c.Action != act || c.Target != target {
			return errConflict
		}
		return nil
	case sql.ErrNoRows:
	default:
		return errDisk
	}
	next := s.state.Clone()
	if err := next.Apply(seat, c.Action, c.Target); err != nil {
		return err
	}
	data, e := json.Marshal(next)
	if e != nil {
		return errDisk
	}
	result, e := tx.Exec("UPDATE night SET state=? WHERE id=1 AND state=?", data, s.committed)
	if e != nil {
		return errDisk
	}
	if changed, err := result.RowsAffected(); err != nil || changed != 1 {
		return errors.New("Сохранение изменено в другом окне. Откройте ночь заново")
	}
	if _, e = tx.Exec("INSERT INTO receipt(seat,ticket,action,target) VALUES(?,?,?,?)", seat, c.ID, c.Action, c.Target); e != nil {
		return errDisk
	}
	if tx.Commit() != nil {
		return errDisk
	}
	s.state = next
	s.committed = data
	return nil
}

// VerifyReplay reads a test save without emitting anyone's choices.
func VerifyReplay(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	u := url.URL{Scheme: "file", Path: abs}
	db, err := sql.Open("sqlite3", u.String()+"?mode=ro")
	if err != nil {
		return err
	}
	defer db.Close()
	var mode, v string
	var saved []byte
	if err = db.QueryRow("SELECT rules,mode,state FROM night").Scan(&v, &mode, &saved); err != nil {
		return err
	}
	if v != rules {
		return errors.New("incompatible rules")
	}
	rows, err := db.Query("SELECT seq,seat,action,target FROM receipt ORDER BY seq")
	if err != nil {
		return err
	}
	defer rows.Close()
	g := game.New(mode)
	for rows.Next() {
		var seq, seat int
		var action, target string
		if err = rows.Scan(&seq, &seat, &action, &target); err != nil {
			return err
		}
		if err = g.Apply(seat, action, target); err != nil {
			return fmt.Errorf("replay diverged at %d", seq)
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	encoded, err := json.Marshal(g)
	if err != nil {
		return err
	}
	if !bytes.Equal(saved, encoded) {
		return errors.New("different final state")
	}
	return nil
}

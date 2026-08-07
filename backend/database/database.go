package database

import (
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"errors"

	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/argon2"
)

func InitializeDB() *sql.DB {
	db, err := sql.Open("mysql", "root:root@/")
	_, err = db.Exec("create database if not exists appdb;")
	if err != nil {
		panic(err)
	}
	db.Close()

	db, err = sql.Open("mysql", "root:root@/appdb?multiStatements=true")
	if err != nil {
		panic(err.(*mysql.MySQLError).Message)
	}

	_, err = db.Exec(`
	create table if not exists users (
		id int primary key auto_increment,
		username varchar(64) not null unique,
		passwd binary(32) not null
	);
	`)

	if err != nil {
		panic(err.(*mysql.MySQLError).Message)
	}

	return db
}

func AddUser(db *sql.DB, username string, password string) error {
	var salt [8]byte
	if _, err := rand.Read(salt[:]); err != nil {
		return err
	}

	rawHash := argon2.IDKey([]byte(username), salt[:], 1, 2*1024, 2, 24)
	hash := append(rawHash, salt[:]...)

	stmt, err := db.Prepare("insert into users(username, passwd) values (?, ?)")
	if err != nil {
		return err
	}

	_, err = stmt.Exec(username, hash)
	return err
}

// returns true if valid
func ChkUser(db *sql.DB, username string, password string) (bool, error) {
	var userId int
	var hashPasswd []byte = make([]byte, 32)

	err := db.QueryRow("select id, passwd from users where username = ?", username).Scan(&userId, &hashPasswd)
	if err != nil {
		return false, err
	}

	rawHash := argon2.IDKey([]byte(username), hashPasswd[24:32], 1, 2*1024, 2, 24)
	if subtle.ConstantTimeCompare(rawHash[0:24], hashPasswd[0:24]) == 1 {
		return true, nil
	}

	return false, errors.New("Invalid username or password!")
}

// returns true if success
func DelUser(db *sql.DB, username string, password string) (bool, error) {
	valid, err := ChkUser(db, username, password)
	if valid {
		_, err = db.Exec("delete from users where username = ?", username)
		return err == nil, err
	}

	return false, err
}

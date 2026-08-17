package database

import (
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"errors"
	"fmt"

	"backend/types"

	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/argon2"
)

func InitializeDB() *sql.DB {
	db, err := sql.Open("mysql", "root:root@/")
	_, err = db.Exec("create database if not exists lifty_db;")
	if err != nil {
		panic(err)
	}
	db.Close()

	db, err = sql.Open("mysql", "root:root@/lifty_db?multiStatements=true")
	if err != nil {
		panic(err.(*mysql.MySQLError).Message)
	}

	_, err = db.Exec(`
	create table if not exists users (
		id int primary key auto_increment,
		username varchar(64) not null unique,
		passwd binary(32) not null
	);

	create table if not exists artists (
		id int primary key auto_increment,
		mbid char(36) not null unique,
		artist_name varchar(255) not null
	);

	create table if not exists songs (
		id int primary key auto_increment,
		mbid char(36) not null unique,
		title varchar(255) not null,
		artist_id int,
		foreign key (artist_id) references artists(id)
	);

	create table if not exists user_playlist (
		id int primary key auto_increment,
		user_id int not null,
		song_id int not null,
		foreign key (user_id) references users(id) on delete cascade,
		foreign key (song_id) references songs(id)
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
func ChkUser(db *sql.DB, username string, password string) (bool, int, error) {
	var userId int
	var hashPasswd []byte = make([]byte, 32)

	err := db.QueryRow("select id, passwd from users where username = ?", username).Scan(&userId, &hashPasswd)
	if err != nil {
		return false, 0, err
	}

	rawHash := argon2.IDKey([]byte(username), hashPasswd[24:32], 1, 2*1024, 2, 24)
	if subtle.ConstantTimeCompare(rawHash[0:24], hashPasswd[0:24]) == 1 {
		return true, userId, nil
	}

	return false, 0, errors.New("Invalid username or password!")
}

// returns true if success
func DelUser(db *sql.DB, username string, password string) (bool, error) {
	valid, _, err := ChkUser(db, username, password)
	if valid {
		_, err = db.Exec("delete from users where username = ?", username)
		return err == nil, err
	}

	return false, err
}

func QuerySongs(db *sql.DB, songTitle string, limit, page int) (songs []types.Song, err error) {
	rows, err := db.Query(`
			select songs.mbid, songs.title, artists.mbid, artists.artist_name from songs 
			inner join artists on songs.artist_id = artists.id 
			where songs.title like ? limit ? offset ?
			`, fmt.Sprintf("%s%%", songTitle), limit, page*limit)
	if err != nil {
		return songs, err
	}

	for rows.Next() {
		var s types.Song
		rows.Scan(&s.Mbid, &s.Name, &s.Artist.Mbid, &s.Artist.Name)
		songs = append(songs, s)
	}

	if err = rows.Err(); err != nil {
		return songs, err
	}

	return songs, nil
}

func QueryPlaylist(db *sql.DB, userId, limit, page int) ([]types.Song, error) {
	rows, err := db.Query(`
		select
			songs.mbid,
			songs.title,
			artists.mbid,
			artists.artist_name
		from user_playlist
		inner join songs on user_playlist.song_id = songs.id
		inner join artists on songs.artist_id = artists.id
		where user_playlist.user_id = ?
		limit ? offset ?
	`, userId, limit, page*limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	songs := []types.Song{}

	for rows.Next() {
		var s types.Song

		err := rows.Scan(
			&s.Mbid,
			&s.Name,
			&s.Artist.Mbid,
			&s.Artist.Name,
		)
		if err != nil {
			return nil, err
		}

		songs = append(songs, s)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return songs, nil
}

func AddToPlaylist(db *sql.DB, userId int, mbid string) error {
	var songId int

	err := db.QueryRow(
		"select id from songs where mbid = ?",
		mbid,
	).Scan(&songId)
	if err != nil {
		return err
	}

	_, err = db.Exec(
		"insert into user_playlist(user_id, song_id) values (?, ?)",
		userId,
		songId,
	)

	return err
}

func DelFromPlaylist(db *sql.DB, userId int, mbid string) error {
	var songId int

	err := db.QueryRow(
		"select id from songs where mbid = ?",
		mbid,
	).Scan(&songId)
	if err != nil {
		return err
	}

	_, err = db.Exec(
		"delete from user_playlist where user_id = ? and song_id = ?",
		userId,
		songId,
	)

	return err
}

package repository

var insertUser string = `
		INSERT INTO storage.users (login, password)
		VALUES ($1, $2);
	`
var selectUserLogin string = `SELECT login, password FROM accum_system.users WHERE login = $1`

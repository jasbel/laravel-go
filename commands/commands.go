package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&PruneDrafts{},
	&PruneTokens{},
	&BackupDB{},
	&DBInfo{},
	&CreateUser{},
	&ChangePassword{},
}

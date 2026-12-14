// Package commands holds the application's console commands.
package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&CMSAdmin{},
}

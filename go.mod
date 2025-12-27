module vcip

go 1.25.5

require golang.org/x/term v0.38.0
require golang.org/x/sys v0.39.0 // indirect

replace golang.org/x/term => gitea.gsrcloud.ru/gsrlabs/term.git v0.38.0
replace golang.org/x/sys => gitea.gsrcloud.ru/gsrlabs/sys.git v0.39.0

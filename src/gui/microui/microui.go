//go:generate sobind -o extern.go -pkg mu -I ../../../c-src/microui/ -scope ../../../c-src/microui/   -style=go -rename=rename.txt -strip mu_ ../../../c-src/microui/microui.h
package mu

//so:include  <microui/microui.h>

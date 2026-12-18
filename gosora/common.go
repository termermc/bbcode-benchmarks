// Helpers from common/parser.go in https://github.com/Azareal/Gosora at 553e66b59003e4b6682fbe8d6b19e479b37d8609,
// copied here in December 2026.
//
// Copyright Azareal. Licensed under the GNU General Public License, version 3: see LICENSE.

package bbcode

var SpaceGap = []byte("          ")
var InvalidURL = []byte("<red>[Invalid URL]</red>")
var URLOpen = []byte("<a href='")
var URLOpen2 = []byte("'>")
var URLClose = []byte("</a>")

func PartialURLStringLen2(d string) int {
	i := 0
	if len(d) >= 6 {
		//log.Print(string(d[0:5]))
		if d[0:6] == "ftp://" || d[0:6] == "git://" {
			i = 6
		} else if len(d) >= 7 && (d[0:7] == "http://" || d[0:7] == "ipfs://" || d[0:7] == "ipns://") {
			i = 7
		} else if len(d) >= 8 && d[0:8] == "https://" {
			i = 8
		}
	} else if len(d) >= 2 && d[0] == '/' && d[1] == '/' {
		i = 2
	}

	// ? - There should only be one : and that's only if the URL is on a non-standard port. Same for ?s.
	for ; len(d) > i; i++ {
		ch := d[i]
		if ch != '\\' && ch != '_' && ch != '?' && ch != '&' && ch != '=' && ch != '@' && ch != '#' && ch != ']' && !(ch > 44 && ch < 60) && !(ch > 64 && ch < 91) && !(ch > 96 && ch < 123) { // 57 is 9, 58 is :, 59 is ;, 90 is Z, 91 is [
			//log.Print("Bad Character: ", ch)
			return i
		}
	}
	//log.Print("Data Length: ",len(d))
	return len(d)
}

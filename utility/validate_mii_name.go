package utility

import (
	"encoding/binary"
	"fmt"
	"regexp"
	"slices"
	"unicode/utf16"

	"github.com/PretendoNetwork/nex-go/v2/types"
)

// * https://www.3dbrew.org/wiki/Mii
const (
	miiDataSize       = 0x60
	miiDataNameOffset = 0x1A
	miiDataNameSize   = 0x14
)

var invalidMiiNameCharacters = regexp.MustCompile(`[^\p{L}\p{P}\d\n\r$^¨←→↑↓√|¦⇒⇔¤¢€£¥™©®+×÷=±∞` + "`" + `΄΅˘˙¸˛~˜°¹²³♭♪¬¯¼½¾♡♥●◆■▲▼☆★♀♂<> ]`)

// ValidateMiiName checks to see if either the input string name or the input Mii data
// contain invalid characters
func ValidateMiiName(name types.String, data types.Buffer) error {
	if invalidMiiNameCharacters.MatchString(string(name)) {
		return fmt.Errorf("Mii name %q contains invalid characters", string(name))
	}

	if len(data) != miiDataSize {
		return fmt.Errorf("Invalid Mii data length %d", len(data))
	}

	chars := make([]uint16, miiDataNameSize/2)
	binary.Decode(data[miiDataNameOffset:miiDataNameOffset+miiDataNameSize], binary.LittleEndian, chars)

	if i := slices.Index(chars, 0); i != -1 {
		chars = chars[:i]
	}

	name = types.String(utf16.Decode(chars))

	if invalidMiiNameCharacters.MatchString(string(name)) {
		return fmt.Errorf("Mii data name %q contains invalid characters", string(name))
	}

	return nil
}

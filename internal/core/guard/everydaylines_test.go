package guard

import (
	"testing"

	"github.com/intentdriven/abcd/internal/abcdhome"
)

// underHome is a lane of a worktree under abcd's home folder.
const underHome = "/worktrees/0123456789abcdef0123456789abcdef01234567/lane"

// TestAMemberNamedThroughAVariableIsNoAbsolutePath: unpacking into a named
// folder a member spelled with a variable is everyday work.
func TestAMemberNamedThroughAVariableIsNoAbsolutePath(t *testing.T) {
	reg := homeRegistry(t)
	expectAllowed(t, reg, "", []string{
		`tar -xzf rg.tgz -C build "ripgrep-$V/rg"`,
		`tar -xzf rg.tgz -C ~/proj/build "ripgrep-$V/rg"`,
		`tar -xf dist.tar -C out "pkg-${VERSION}/bin"`,
		`tar -xzf release.tgz "tool-$(uname -s)/tool"`,
		`tar -xzf "node-$V.tgz" -C vendor`,
		`tar -xzf "$ARCHIVE" -C build`,
		`tar xzf "$f" -C build`,
		`tar -xzf go.tgz -C "$HOME/sdk" "go$V/bin/go"`,
		`tar --extract --file="$ARCHIVE" -C build "$member"`,
		`tar -xzf a.tgz -C build "$NAME"`,
		`tar -xf /tmp/a.tar -C ` + homeDir + underHome + ` "dir-$V/file"`,
		`tar -xzf a.tgz -C ~/proj`,
		`mkdir -p ` + homeDir + underHome,
		`cp -R src/. ~/proj`,
	})
}

// TestAFileMovedCopiedOrLinkedIntoAFolderIsNotAWholeTree: a file lands under
// its own name.
func TestAFileMovedCopiedOrLinkedIntoAFolderIsNotAWholeTree(t *testing.T) {
	reg := homeRegistry(t)
	expectAllowed(t, reg, "", []string{
		`mv "$TMP/report.pdf" ~/`,
		`mv "$TMPDIR/out.log" ~/`,
		`mv "$BUILD/app" ~/`,
		`mv "$TMP/a.txt" "$TMP/b.txt" ~/`,
		`mv "$HOME/Downloads/data.csv" ~/proj/data/`,
		`mv "$out/coverage.html" ~/Desktop/`,
		`cp "$TMP/notes.md" ~/`,
		`cp -R "$SRC/assets" ~/`,
		`mv "$SRC/main.go" ` + homeDir + underHome + `/`,
		`mv -n "$dir/patch.diff" ` + homeDir + underHome + `/`,
		`mv "$f" ~/`,
		`mv "report-$DATE.pdf" ~/`,
		`cp "$f" ~/`,
		`cp "report-$DATE.pdf" ~/`,
		`cp -R "$d" ~/`,
		`ln -s "$f" ~/`,
		`ln "report-$DATE.pdf" ~/`,
		`rsync -a "$f" ~/`,
		`rsync -a "report-$DATE.pdf" ~/`,
		`rsync -a notes.txt ~/`,
		`mv proj/ ~/`,
		`mv "$d/" ~/`,
		`rsync -a server:report.pdf ~/`,
		`rsync -a user@server:/var/log/app.log ~/`,
	})
	expectBlockVia(t, reg, facilitatorStoreEntryID, "", []string{
		`mv "$TMP/config.json" ` + homeDir + `/`,
		`cp "$TMP/config.json" ` + homeDir,
		`mv "$TMP/` + abcdhome.Rel() + `" ~/`,
		`mv /tmp/` + abcdhome.Rel() + `/ ~/`,
		`mv "$TMP/x/." ~/`,
		`rsync -a "$TMP/x/" ~/`,
		`rsync -a server:x/ ~/`,
		`rsync -a server: ~/`,
		`rsync -a server:config.json ` + homeDir + `/`,
		`mv "$x.noindex" ~/`,
		`cp "conf$x" ` + homeDir + `/`,
		`rsync -a "$TMP/config.json" ` + homeDir + `/`,
	})
}

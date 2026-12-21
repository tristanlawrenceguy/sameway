package channels_test

import (
	"testing"

	"github.com/tristanlawrenceguy/sameway/internal/server/servertest"
)

// TestMain keeps this computer's folders out of the tests (servertest.Main).
func TestMain(m *testing.M) { servertest.Main(m) }

// The channels' tests use the whole server, as a person and Twilio and
// Telegram do, with the helpers the server's own tests use, under the
// same names.
var (
	newAppAt   = servertest.At
	tonight    = servertest.Tonight
	get        = servertest.Get
	postForm   = servertest.PostForm
	after      = servertest.After
	wantStatus = servertest.WantStatus
	truncate   = servertest.Truncate
)

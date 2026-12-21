package cli

import "runtime"

// onPhone says this copy of Sameway was built to run on a phone or
// tablet, inside the Android app (android/): the workspace is opened
// knowing it (app.Options.Phone), so its pages and its assistant offer
// what a phone can do, and it does not look for a release of itself,
// which comes as a new version of the app.
var onPhone = runtime.GOOS == "android"

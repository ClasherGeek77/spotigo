# Security

spotigo runs a browser with an ad-blocker extension and an injected macOS library, so it is security-sensitive.

Report a vulnerability privately with GitHub's "Report a vulnerability" button in this repository's Security tab. Please
do not open a public issue for it. Include the platform, the spotigo version (`spotigo version`) and the steps to
reproduce.

Scope notes:

- spotigo never stores or sends Spotify credentials; the login lives only in the Chrome profile `~/.spotigo/profile`.
- The ad-blocker extension is a fork limited to Spotify hosts with remote rules disabled.
- The macOS app is a copy of the installed Chrome, re-signed ad hoc; nothing in `/Applications` is modified.

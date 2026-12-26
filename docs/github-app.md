# GitHub App

The easiest way to deploy from GitHub. In **System Settings → GitHub App**, click **Create GitHub App**
(optionally under an organization), confirm on GitHub, then install the app on the repositories you deploy.
After that, new projects offer **GitHub App** as the source: choose the account and repository, done.

- **Your own app, your own keys.** Dockup uses GitHub's
  [manifest flow](https://docs.github.com/apps/sharing-github-apps/registering-a-github-app-from-a-manifest):
  GitHub creates a private app owned by you and returns its private key, webhook secret and OAuth client to
  this hub only. They are encrypted with the instance key in `state.json` and never leave the hub. No
  credentials are compiled into Dockup.
- **Short-lived tokens.** Each build mints a token that is valid for one hour, read-only, and limited to the
  one repository it deploys. Agents receive only that token, never the app key.
- **Push-to-deploy.** The app's webhook (`<DOCKUP_URL>/hooks/github`, signed) deploys every project that
  builds the pushed repository and branch.
- **Pull request previews.** Projects that turn them on get a stack per open pull request, removed when it
  closes. Apps created before previews need the *Pull requests* permission and event added: see
  [Pull request previews](previews.md#what-you-need).
- **Sign in with GitHub** is enabled through the app; no `DOCKUP_GITHUB_CLIENT_ID` needed.
  (If you set those variables, they are used for sign-in instead.)
- Needs a public HTTPS address: set `DOCKUP_URL=https://…` before creating the app, since GitHub sends
  webhooks and sign-in callbacks there.
- Disconnecting forgets the app in Dockup. Delete it on GitHub too (*Settings → Developer settings → GitHub Apps*).

[Back to the docs](README.md)

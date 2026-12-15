# Contributing

## Report a bug

Open a [GitHub issue](https://github.com/harryvondiesel-web/website-agent-readiness/issues) with your OS, Go and browser versions, the commit or release, what you tried, what you expected and what happened. Say whether you used the demo or a website. A small fictional HTML example and the affected finding usually suffice.

Keep credentials, signed URLs, private reports and customer downloads out of issues and pull requests. Report sensitive problems privately to the maintainer.

## Submit a change

1. Follow the [local setup](README.md#fresh-install-and-launch). Create a branch from `main` in your fork or authorized checkout.
2. Keep the change focused. Use offline fixtures for regressions and preserve the local-only server, request limits and distinction between website and demo evidence.
3. Format changed Go files with `gofmt`. Run the [repository checks](README.md#reproduce-the-tests), including the optional browser suite for interface or download changes when available.
4. Open a pull request against `main`. Describe the problem, the fix, the checks you ran and anything you could not verify.

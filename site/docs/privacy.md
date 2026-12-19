---
description: What this site measures, what your browser sends to third parties when you read it, and how to opt out.
---

<!-- GDPR Art. 13 information notice.

     Any new third-party integration (a font, a badge, an embedded player, a
     script, a measurement tool) has to appear in the table below in the same
     commit that adds it. Reading the .md files is not enough: also check
     mkdocs.yml, overrides/ and the built HTML. -->

# 🔒 Privacy

No account, no form, no advertising, and no cookies of its own. What remains is
what the audience measurement records, and what your browser fetches from third
parties in order to display these pages. Both are described here.

## Who publishes this site

Matthieu Vincent ([@yodamad](https://github.com/yodamad)).

## The audience measurement

It uses [umami](https://umami.is), **self-hosted on my own server**
(`tethys.yodamad.fr`). No analytics company is in the loop, nothing is sold on,
and there is no tracking from one site to another.

Recorded per visit: browser, operating system, device type, screen size,
language, and an approximate location derived from the IP address (country,
region, city). Then, for each page view: the page address and its query string,
the domain and path you came from, the page title, the timestamp, the event
type, and any campaign parameters (`utm_*`, plus the click identifiers some
platforms append: `gclid`, `fbclid` and their equivalents).

**Your IP address and your user agent are not kept** as such: they are used to
work out the location above, the browser and system labels, and a session
identifier, then discarded. That identifier is a pseudonym: it carries no name,
no account and no address.

The lawful basis for this measurement is **legitimate interest** (GDPR Art.
6(1)(f)): knowing which pages get read, without trying to know by whom.

## What your browser asks of third parties

Displaying a page of this site sends requests to servers that are not mine. Each
of them sees at least your IP address, your user agent and the page the request
came from.

| Third party | On which pages | Why |
| --- | --- | --- |
| `fonts.googleapis.com`, `fonts.gstatic.com` (Google) | **All** | The site's typefaces |

The site is hosted on GitHub Pages, so GitHub logs connections to its own
servers, under its own policy.

## Cookies and local storage

**This site sets no cookies of its own**: the audience measurement works without
them. The theme uses your browser's local storage for display preferences (such
as light/dark mode) and for search. That data stays in your browser and is not
sent anywhere.

## Retention

The statistics stay on the server that hosts umami, and are kept there for as
long as they serve to follow the site's readership, until I delete them. There
is no automatic purge in place at present.

## Your rights

The GDPR gives you rights of access, rectification, erasure and objection. The
statistics are not attached to any identifiable person (no account, no stored
IP), so I have no way to find "your" rows in order to show them to you or delete
them. The only erasure available is wholesale, of every statistic the site has;
write to me and we will work out what actually answers your request.

You may also lodge a complaint with the [CNIL](https://www.cnil.fr/en), the
supervisory authority with jurisdiction here.

## Opting out

1. Most content blockers stop the script: it is called `script.js` and posts to
   `/api/send`, two names the common blocking lists know.
2. Block the host `tethys.yodamad.fr` in your browser or your DNS resolver.
   Nothing works around that block: collection goes through no relay served
   from this domain.
3. For the fonts, the same blocker is enough: the pages stay readable without
   them.

Nothing is degraded if you opt out: there is no feature sitting behind the
measurement.

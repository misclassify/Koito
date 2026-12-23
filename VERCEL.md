# Deploying Koito on Vercel

1. Create a **libSQL** database in Turso (the Vercel Marketplace has Turso). Copy its URL and token.
2. Push this folder to GitHub and import it in Vercel.
3. Add environment variables, then deploy:
   - `KOITO_TURSO_URL` (libsql://...)
   - `KOITO_TURSO_TOKEN`
   - `KOITO_DEFAULT_PASSWORD` (login user is `admin`)
   - `KOITO_LOGIN_GATE=true` if your stats should be private
4. In your scrobbler, set the ListenBrainz URL to `https://<project>.vercel.app/apis/listenbrainz`
   and use the API key from Koito's settings.

To import history, run Koito on your own computer with the same Turso variables and put the
export files in `$KOITO_CONFIG_DIR/import`.

## Known limits
- Not yet compiled or tested against Turso.
- "Now playing", rate limiting and caches are per instance.
- The ListenBrainz relay and startup backfills are best-effort.
- Image uploads over 4.5 MB fail.
- Pages that query per row may be slow. Put Vercel and Turso in the same region.

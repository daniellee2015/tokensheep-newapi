# Semantic stream timing production acceptance

The stream timing and write-failure batch is deployed through PR #24. The image was built by GitHub Actions, pulled by digest, and verified on both NewAPI instances. This release does not change channel configuration, prompts, model mappings, prices, or usage amounts.

- PR: https://github.com/daniellee2015/tokensheep-newapi/pull/24
- Main revision: `e3248b2c50895ecaf9c74fe8fb05f4b9fbda739e`
- Image workflow: https://github.com/daniellee2015/tokensheep-newapi/actions/runs/41321786227
- Version: `20261101-e3248b2`
- Digest: `sha256:b44d35202f03afb3ff23d0224236d2f0e914accc868e94ea616752b5fea93b58`
- Public switch: 2026-11-01 15:55:40 UTC (23:55:40 Beijing).
- Both instances finalized: 2026-11-01 16:02:34 UTC (2026-11-02 00:02:34 Beijing).

## Acceptance

Before publication, root Go tests passed 1,785 tests/subtests, with four configured external database migration skips. The focused race run passed 145 tests; the web suite passed 362 tests in 60 files. Root vet/build, independent relaykit build/tests, frontend typechecking, touched-file checks, and frontend build passed. Node 26's experimental Web Storage disrupted the first UI run; rerunning with that feature disabled passed without changing application source. Native and converted real-capture replay passed 18 cases, retaining payload and usage contracts, with only documented generated fields normalized in converted replay.

On the candidate, JSON Messages, streamed Messages, a genuine previously signed history continuation, a Read tool call, tool-result continuation, and streamed Chat all returned complete HTTP 200 responses. Public streamed Messages passed after switching, and again after restoring the dual-instance route. Both containers are healthy, with zero restarts and no OOM, and the environment file hash is unchanged.

The new records explicitly use `frt_metric=downstream_first_content`. A tool request recorded its first upstream event at 45 ms and its first downstream tool content at 1,859 ms. A Chat request recorded its first event at 1,622 ms and first text at 4,848 ms. The first public verification recorded first text at 1,651 ms in NewAPI, while the external client observed it at 2,822 ms. These are different measurement boundaries, not claims that model generation or client rendering always takes 1–2 seconds.

## Existing failure retained

The same Responses request returned HTTP 503 on both the new candidate and the old public instance. Channel 173 uses the Claude adapter (type 14), whose Responses conversion returned `convert_request_failed` / `not implemented` before Kiro was called. This release did not modify that channel. Responses routing remains a separate unfinished item and is not counted as a passing production test.

## Deployment and rollback

Only the four existing NewAPI Caddy routes changed during the rollout. Each old container was removed from routing and observed with zero established requests for two samples before replacement. The original dual-route Caddy content was restored after both new instances became healthy; the live Caddy configuration equals the adapted on-disk configuration. Other application routes were untouched.

The first preparation attempt wrote a Caddy file unreadable by the service account, and its reload failed. Live configuration had not changed. The original content was restored; file access was corrected to `root:caddy` mode `0640`; subsequent atomic writes preserved ownership and mode. The second preparation and final switches succeeded. This operational error is not omitted from the release record.

Server rollback evidence is in `/data/new-api/backups/semantic-stream-e3248b2-20261101-r2`. The former `tokensheep-newapi:20261030-ratelimit-billing-fallback` image is retained. Rollback should replace an unrouted instance with that image, verify health, switch traffic to it, and drain the other instance. Do not restore an old database snapshot or stop active streams.

The repository was public before this batch; visibility was not changed. K2A remained on its separately verified `6ddd945` release. Its Bazaar report targets K2A directly and was completed before this NewAPI switch; that report cannot be caused by this timing deployment.

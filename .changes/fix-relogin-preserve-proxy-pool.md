---
bump: patch
---

fix(dashboard): preserve proxy pool across re-login

Re-logging in (re-OAuth, re-key, overwrite the same account) rewrote the
connection's data blob from the login payload alone. The login modal never
sends `proxyPoolId`, so a pool binding configured on the first login came back
as "none" after every subsequent login on /providers/opencode.

The overwrite and duplicate-account replace paths now keep the stored
`proxyPoolId` (and its `providerSpecificData` mirror) when the incoming body
does not mention a proxy pool. An explicit unbind (`proxyPoolId: null` on
PUT /api/connections) is unchanged.

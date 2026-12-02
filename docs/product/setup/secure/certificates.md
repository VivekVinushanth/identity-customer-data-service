# Certificates

CDD serves HTTPS, and calls the Identity Server over HTTPS. So:

- CDD needs a certificate for the names it is reached by
- the Identity Server trusts CDD's certificate
- CDD trusts the Identity Server's certificate

## The default key pair

A pack carries WSO2 Identity Server's default key pair as its `server.crt` and
`server.key`, and trusts that certificate in `trust_store.pem`. A default
Identity Server already trusts the same certificate, so on one host the two work
together with no certificate set up on either side.

That certificate is issued for `localhost` only, and **its private key is in
every Identity Server download**. Anyone holding it can present themselves as
that CDD, or as that Identity Server. Replace it before a deployment carries
real traffic.

## Replace CDD's certificate

1. Get a certificate for every name CDD is reached by (see
   [Names](../configure/hostnames-cookies-cors.md#names)), with its private key,
   in PEM. A name browsers reach needs a certificate browsers trust.
2. Put them in `tls.cert_dir` as `server.crt` and `server.key` (or set
   `tls.server_cert` and `tls.server_key`). Make the key readable by the CDD
   user only.
3. Restart CDD.

## Trust CDD in the Identity Server

Add CDD's certificate, or the CA that issued it, to the Identity Server's trust
store, and restart the Identity Server:

```bash
keytool -importcert -noprompt -alias cds \
  -file <CDD_HOME>/repository/resources/security/server.crt \
  -keystore <IS_HOME>/repository/resources/security/client-truststore.p12 \
  -storetype PKCS12 -storepass <trust-store-password>
```

> **To complete:** confirm the trust store file and type for each supported
> Identity Server version.

## Trust the Identity Server in CDD

Add the Identity Server's certificate, or its CA, to `trust_store.pem`, and
restart CDD:

```bash
openssl s_client -connect is.example.com:9443 -servername is.example.com </dev/null 2>/dev/null \
  | openssl x509 >> <CDD_HOME>/repository/resources/security/trust_store.pem
```

Check that what you add is the certificate you expect before trusting it. With
`tls.trust_store` empty, CDD trusts the system's CAs instead.

## Client certificates

With `tls.mtls_enabled: true`, CDD presents its own certificate as a client
certificate when it calls the Identity Server. CDD does not ask its own callers
for a client certificate.

## In containers

Mount the certificate and key over `tls.cert_dir` rather than building them
into the image, and add CDD's certificate to the trust store in the Identity
Server's image. See [Containers](../deploy/containers.md).

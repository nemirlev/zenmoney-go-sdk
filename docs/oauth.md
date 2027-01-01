# Getting a ZenMoney access token

The SDK takes an access token in `api.NewClient`. Your application handles
OAuth, stores credentials and replaces expired tokens. If you already have
an access token, [set `ZENMONEY_TOKEN` and run the example](../examples/README.md#running-the-api-examples).

For personal use, the [official ZenMoney authorization guide](https://github.com/zenmoney/ZenPlugins/wiki/ZenMoney-API#авторизация)
also describes how to get a token through an existing service. Only grant
access to a service you trust with your financial data. If it supplies just
an access token, return to that service for a replacement.

## Register and obtain a code

1. Follow the registration link in the official guide.
   Register your application's HTTPS callback URL as `redirect_uri`. Use the
   issued `consumer_key` as `client_id` and `consumer_secret` as `client_secret`.
   Keep the secret on your server.
2. Generate an unpredictable, single-use [state value](https://www.rfc-editor.org/rfc/rfc9700.html#section-4.7.1)
   tied to the user's browser session. Direct the browser to the following
   URL, replacing the placeholders and URL-encoding each query value.

   ```text
   https://api.zenmoney.ru/oauth2/authorize/?response_type=code&client_id=CLIENT_ID&redirect_uri=https%3A%2F%2Fexample.org%2Fcallback&state=ONE_TIME_STATE
   ```

3. At the registered callback, compare the returned `state` with the stored
   value and consume it once. Stop on missing or mismatched state, denial,
   an OAuth error or a missing `code`. Exchange the code once on your server.

## Exchange the code

POST to `https://api.zenmoney.ru/oauth2/token/` with
`Content-Type: application/x-www-form-urlencoded`. Use a form encoder and
the exact same redirect URI as above. The encoded body has this shape.

```text
grant_type=authorization_code&client_id=CLIENT_ID&client_secret=CLIENT_SECRET&code=AUTHORIZATION_CODE&redirect_uri=https%3A%2F%2Fexample.org%2Fcallback
```

On success, read `access_token` from the JSON response. Store it and any
`refresh_token` securely per user. Pass only the raw access token to the SDK.
Keep callback query strings, form bodies, token responses and authorization
headers out of application and proxy logs.

## Expiry and refresh

Use the returned `expires_in` (seconds from issuance) to schedule renewal
before expiry. The lifetime in the ZenMoney guide is an example. If the
field is absent, handle rejection without assuming a fixed lifetime.

The guide shows a refresh token in the response but does not specify a
refresh request. If ZenMoney supports the [OAuth 2.0 refresh grant](https://www.rfc-editor.org/rfc/rfc6749.html#section-6)
for your client and issued a refresh token, authenticate the client as
agreed with ZenMoney and POST the following form to the same token endpoint.

```text
grant_type=refresh_token&refresh_token=REFRESH_TOKEN
```

Save the replacement access token and expiry. Replace the stored refresh
token if the response includes a new one. If refresh is unavailable or
the grant is rejected, ask the user to authorize again. For a transient
failure, return the error and try later.

## Retry a read once

A client keeps the token it was created with. Changing the environment
only affects programs that read it again. Create a new client with the
replacement token and the same options.

This helper uses `context`, `errors`, and the SDK's `api` and `models` packages.
Supply a `renew` function that obtains and stores a replacement or returns
an error. A missing token fails at construction. An HTTP 401 or 403 during
the read triggers at most one renewal and one more `FullSync` call.

```go
func fullSync(ctx context.Context, token string, renew func(context.Context) (string, error),
	opts ...api.Option) (models.Response, error) {
	client, err := api.NewClient(token, opts...)
	if err != nil {
		return models.Response{}, err
	}
	resp, err := client.FullSync(ctx)
	var apiErr *api.Error
	if !errors.As(err, &apiErr) || apiErr.Code != api.ErrInvalidToken {
		return resp, err
	}

	next, err := renew(ctx)
	if err != nil {
		return models.Response{}, err
	}
	client, err = api.NewClient(next, opts...)
	if err != nil {
		return models.Response{}, err
	}
	return client.FullSync(ctx)
}
```

If the second read is rejected, stop and check the account's permissions
before requesting authorization again. For writes with an uncertain outcome,
[reconcile changes before resubmitting](../README.md#retrying-sync-writes).

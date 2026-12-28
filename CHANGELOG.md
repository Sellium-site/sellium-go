# Changelog

## 0.2.0 (2026-12-28)

### Added

- `POST /checkout`: `client.Checkout.Create`.
- `POST /customers/{email}/balance/topup`: `client.Customers.TopupBalance`.
- Webhook signature verification: `sellium.VerifyWebhookSignature`. It accepts both store event webhooks and dynamic delivery calls.
- `APIError.Details` (extra fields such as `missing_fields`) and `APIError.RetryAfter` on a 429.
- `NullFields` on `UpdateProductRequest`, `UpdateCouponRequest` and `UpdateGroupRequest`, to clear a value.
- Product `Variants`, `StoreID` and `UnlimitedStock`, customer balance, and the order fields the API returns
  (`ProductID`, `UpdatedAt`, delivery, refund and subscription details).
- `CouponResponse.Coupon()` returns the typed coupon.
- Tests: `go test ./...`.

### Fixed

- An error response with an empty body was returned as success. It is now an `*APIError`.
- One coupon with a fractional value (12.5%) made the whole coupon list fail to decode.
- `Pagination.HasMore` was always false on coupons, groups, feedback, tickets and blacklist.
- IDs are URL-encoded in paths.

### Changed (breaking)

- `Value` is `float64` on `Coupon` and `CreateCouponRequest`, and `*float64` on `UpdateCouponRequest`. Untyped
  constants (`Value: 10`) still compile. An `int` variable needs a conversion.

### Deprecated

- `Orders.Delete`: the API has no such endpoint, so it always fails with a 405. Set the status to `canceled`.

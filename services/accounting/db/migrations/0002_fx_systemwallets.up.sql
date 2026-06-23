-- Reserved, platform-owned system wallets used by cross-currency Exchange:
-- a per-currency FX-suspense bridge + a per-currency fee-income sink. user_id is
-- the well-known platform UUID. The fx_rates table lives in exchange_db, not here.
INSERT INTO accounts (id, public_id, user_id, currency, status) VALUES
  ('00000000-0000-0000-0000-0000000000f1','000000f1-0000-4000-8000-0000000000f1','00000000-0000-0000-0000-0000000000ff','USD','active'), -- FX-suspense USD
  ('00000000-0000-0000-0000-0000000000f2','000000f2-0000-4000-8000-0000000000f2','00000000-0000-0000-0000-0000000000ff','EUR','active'), -- FX-suspense EUR
  ('00000000-0000-0000-0000-0000000000f3','000000f3-0000-4000-8000-0000000000f3','00000000-0000-0000-0000-0000000000ff','IDR','active'), -- FX-suspense IDR
  ('00000000-0000-0000-0000-0000000000e1','000000e1-0000-4000-8000-0000000000e1','00000000-0000-0000-0000-0000000000ff','USD','active'), -- fee-income USD
  ('00000000-0000-0000-0000-0000000000e2','000000e2-0000-4000-8000-0000000000e2','00000000-0000-0000-0000-0000000000ff','EUR','active'), -- fee-income EUR
  ('00000000-0000-0000-0000-0000000000e3','000000e3-0000-4000-8000-0000000000e3','00000000-0000-0000-0000-0000000000ff','IDR','active'); -- fee-income IDR

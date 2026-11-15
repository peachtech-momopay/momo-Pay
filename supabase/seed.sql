-- ローカル開発用のシードデータ（`npx supabase db reset` のたびに入る）
-- 詳細は docs/database.md の stores・products

-- 店舗（今はトラコンの1行だけ）
-- 招待コードはローカル用の値。このファイルは GitHub に上がるので、クラウドには別の値を入れる（INF-1）
insert into public.stores (name, staff_invite_code)
values ('トラコン', 'local-dev-code');

-- 商品
-- バーコードは JAN 13桁（チェックデジット込み）。text 型なので必ず '…' で囲む
insert into public.products (store_id, barcode, name, price, quantity) values
  (1, '4900000000016', 'お茶 500ml',          150, 20),
  (1, '4900000000023', 'おにぎり 鮭',          160, 10),
  (1, '4900000000030', 'チョコ（30円）',        30, 50),  -- 50円未満の確認用
  (1, '4900000000047', 'パン',                200,  1),  -- 在庫1：在庫不足→返金の確認用
  (1, '4900000000054', 'グミ（在庫切れ）',      120,  0),  -- 在庫切れ Toast の確認用
  (1, '4900000000061', '水 500ml',            110, 30),
  (1, '4900000000078', '缶コーヒー',           130, 15),
  (1, '4900000000085', 'ポテトチップス',        180, 12),
  (1, '4900000000092', 'サンドイッチ',          320,  5),
  (1, '4900000000108', 'アイス',              140,  8);

-- 開発用の固定ユーザー（BE-2a が「ログイン中のユーザー」の代わりに使う。ログインには使わない）
-- profiles の行はトリガー（on_auth_user_created）が自動で作る
-- 下の列が欠けると Studio の Authentication 画面（Auth の API）で一覧が出なくなる・500 になるので省かない
insert into auth.users (
  instance_id, id, aud, role, email,
  confirmation_token, recovery_token, email_change_token_new, email_change,
  created_at, updated_at
) values (
  '00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-00000000d001', 'authenticated', 'authenticated', 'dev-user@example.com',
  '', '', '', '',
  now(), now()
);

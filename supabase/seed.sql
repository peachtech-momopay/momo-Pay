-- ローカル開発用のシードデータ（`npx supabase db reset` のたびに入る）
-- 詳細は docs/database.md の stores・products

-- 店舗（今はトラコンの1行だけ）
-- 招待コードはローカル用の値。このファイルは GitHub に上がるので、クラウドには別の値を入れる（INF-1）
insert into public.stores (name, staff_invite_code)
values ('トラコン', 'local-dev-code');

-- 商品
-- バーコードは JAN 13桁（チェックデジット込み）。text 型なので必ず '…' で囲む
-- 容量（volume_ml）は飲み物など容量で分かれる商品だけ。同じ名前で容量違いのシリーズは、name を同じにして volume_ml で分ける
insert into public.products (store_id, barcode, name, volume_ml, price, quantity) values
  (1, '4900000000016', 'お茶',                500, 150, 20),
  (1, '4900000000023', 'おにぎり 鮭',         null, 160, 10),
  (1, '4900000000030', 'チョコ（30円）',      null,  30, 50),  -- 50円未満の確認用
  (1, '4900000000047', 'パン',                null, 200,  1),  -- 在庫1：在庫不足→返金の確認用
  (1, '4900000000054', 'グミ（在庫切れ）',    null, 120,  0),  -- 在庫切れ Toast の確認用
  (1, '4900000000061', '水',                  500, 110, 30),
  (1, '4900000000078', '缶コーヒー',          185, 130, 15),
  (1, '4900000000085', 'ポテトチップス',      null, 180, 12),
  (1, '4900000000092', 'サンドイッチ',        null, 320,  5),
  (1, '4900000000108', 'アイス',              null, 140,  8),
  -- シリーズ（同じ name・容量違い）の確認用
  (1, '4900000000115', 'いろはす',            300, 100, 10),
  (1, '4900000000122', 'いろはす',            500, 130, 10),
  (1, '4900000000139', 'いろはす',           1000, 180,  6),
  (1, '4900000000146', 'いろはす',           2000, 250,  4);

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

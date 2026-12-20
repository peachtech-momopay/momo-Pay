-- DB の見直し（2026-12）：制約・インデックス・権限を固め、商品に容量の列を足す
-- すでにデータがある DB（クラウド）にもそのまま当てられるように、足りない値を埋めてから制約を付ける
-- 詳細は docs/database.md

-- ============================================================
-- 1. created_at を NOT NULL にする（Go のモデルは time.Time で NULL を読めないため）
-- ============================================================
update public.stores   set created_at = now() where created_at is null;
update public.profiles set created_at = now() where created_at is null;
update public.products set created_at = now() where created_at is null;
update public.products set updated_at = created_at where updated_at is null;
update public.orders   set created_at = now() where created_at is null;

alter table public.stores   alter column created_at set not null;
alter table public.profiles alter column created_at set not null;
alter table public.products alter column created_at set not null;
alter table public.products alter column updated_at set not null;
alter table public.orders   alter column created_at set not null;

-- ============================================================
-- 2. products.updated_at を、行が変わるたびに自動で今の時刻にする
-- ============================================================
create function public.set_updated_at()
returns trigger
language plpgsql
set search_path = ''
as $$
begin
  new.updated_at = now();
  return new;
end;
$$;

create trigger products_set_updated_at
  before update on public.products
  for each row execute function public.set_updated_at();

-- ============================================================
-- 3. ロールと店舗：staff は必ず店舗を持ち、user は持たない
-- ============================================================
alter table public.profiles
  add constraint profiles_role_store_check
  check ((role = 'staff') = (store_id is not null));

-- ============================================================
-- 4. 注文の状態と日時をそろえる。放置された注文用に canceled を足す（9.）
-- ============================================================
alter table public.orders add column canceled_at timestamptz;

alter table public.orders drop constraint orders_status_check;
alter table public.orders
  add constraint orders_status_check
  check (status in ('pending', 'paid', 'refunded', 'canceled'));

alter table public.orders
  add constraint orders_paid_at_check
  check (status <> 'paid' or paid_at is not null);
alter table public.orders
  add constraint orders_canceled_at_check
  check ((status = 'canceled') = (canceled_at is not null));

-- ============================================================
-- 5. フロントの anon キーなど（anon・authenticated）からは、テーブルも関数も一切触れないようにする
--    RLS（ポリシー無し）に加えた二重の守り。Go は postgres ロールでつなぐので影響しない
-- ============================================================
revoke all on all tables    in schema public from anon, authenticated;
revoke all on all sequences in schema public from anon, authenticated;
revoke all on all functions in schema public from public, anon, authenticated;

-- これから作るテーブル・関数にも、既定で権限が付かないようにする
alter default privileges for role postgres in schema public revoke all on tables    from anon, authenticated;
alter default privileges for role postgres in schema public revoke all on sequences from anon, authenticated;
alter default privileges for role postgres in schema public revoke all on functions from public, anon, authenticated;

-- ============================================================
-- 6. 空の名前・おかしなバーコードを入れられないようにする
--    商品名と容量を分ける（「いろはす 500ml」→ name = いろはす, volume_ml = 500）
-- ============================================================
alter table public.products add column volume_ml integer;

-- すでにある「〇〇 500ml」の形の商品名を、名前と容量に分ける
update public.products
set volume_ml = (regexp_match(name, '([0-9]+)\s*ml\s*$', 'i'))[1]::integer,
    name      = btrim(regexp_replace(name, '\s*[0-9]+\s*ml\s*$', '', 'i'))
where name ~* '[^0-9\s].*\s*[0-9]+\s*ml\s*$';

alter table public.products
  add constraint products_volume_ml_check check (volume_ml > 0);
alter table public.products
  add constraint products_name_check check (btrim(name) <> '');
alter table public.products
  add constraint products_barcode_check check (barcode ~ '^([0-9]{8}|[0-9]{13})$');  -- JAN 8桁か13桁
alter table public.stores
  add constraint stores_name_check check (btrim(name) <> '');

-- ============================================================
-- 7. auth のユーザーを消したら profiles も消す（注文があるユーザーは orders の外部キーで止まるので、履歴は消えない）
-- ============================================================
alter table public.profiles drop constraint profiles_id_fkey;
alter table public.profiles
  add constraint profiles_id_fkey
  foreign key (id) references auth.users(id) on delete cascade;

-- ============================================================
-- 10. 注文の明細の商品は、注文と同じ店舗のものだけにする
--     order_items に store_id を持たせ、(id, store_id) の複合外部キーで orders・products の両方と結ぶ
-- ============================================================
alter table public.products add constraint products_id_store_id_key unique (id, store_id);
alter table public.orders   add constraint orders_id_store_id_key   unique (id, store_id);

alter table public.order_items add column store_id bigint;
update public.order_items oi set store_id = o.store_id from public.orders o where o.id = oi.order_id;
alter table public.order_items alter column store_id set not null;

alter table public.order_items drop constraint order_items_order_id_fkey;
alter table public.order_items drop constraint order_items_product_id_fkey;
alter table public.order_items
  add constraint order_items_order_fkey
  foreign key (order_id, store_id) references public.orders(id, store_id);
alter table public.order_items
  add constraint order_items_product_fkey
  foreign key (product_id, store_id) references public.products(id, store_id);

-- ============================================================
-- 8. 外部キー・よく使う検索のインデックス（Postgres は外部キーに自動でインデックスを作らない）
--    order_items.order_id は UNIQUE (order_id, product_id) の先頭、products.store_id は UNIQUE (store_id, barcode) の先頭で足りている
-- ============================================================
create index order_items_product_id_store_id_idx on public.order_items (product_id, store_id);
create index orders_user_id_created_at_idx       on public.orders (user_id, created_at desc);
create index orders_store_id_idx                 on public.orders (store_id);
create index profiles_store_id_idx               on public.profiles (store_id);
-- 放置された pending の注文を探す（9.）
create index orders_pending_created_at_idx       on public.orders (created_at) where status = 'pending';

-- MVP で使う5テーブル（stores・profiles・products・orders・order_items）を作る
-- 参照される側から作る：stores → profiles → products → orders → order_items
-- 詳細は docs/database.md

-- 以前のマイグレーション（20260627121426_create_products_table.sql）で作った旧 products を消す。
-- main に入ったマイグレーションは書き換えないルールなので、ここで drop して作り直す。
drop table if exists public.products;

create table public.stores (
  id bigint primary key generated always as identity,
  name text not null,
  staff_invite_code text not null unique,
  created_at timestamptz default now()
);

create table public.profiles (
  id uuid primary key references auth.users(id),   -- on delete cascade は付けない
  display_name text,
  role text not null default 'user' check (role in ('user', 'staff')),
  store_id bigint references public.stores(id),
  created_at timestamptz default now()
);

create table public.products (
  id bigint primary key generated always as identity,
  store_id bigint not null references public.stores(id),
  barcode text not null,
  name text not null,
  price integer not null check (price >= 0),        -- 税込・円
  quantity integer not null default 0 check (quantity >= 0),
  created_at timestamptz default now(),
  updated_at timestamptz default now(),
  unique (store_id, barcode)
);

create table public.orders (
  id uuid primary key default gen_random_uuid(),
  user_id uuid not null references public.profiles(id),
  store_id bigint not null references public.stores(id),
  status text not null default 'pending' check (status in ('pending', 'paid', 'refunded')),
  total_amount integer not null check (total_amount >= 50),
  stripe_payment_intent_id text unique,
  created_at timestamptz default now(),
  paid_at timestamptz
);

create table public.order_items (
  id bigint primary key generated always as identity,
  order_id uuid not null references public.orders(id),
  product_id bigint not null references public.products(id),
  quantity integer not null check (quantity > 0),
  unit_price integer not null check (unit_price >= 0),  -- 買った時点の価格
  unique (order_id, product_id)
);

-- フロントの anon キーで Supabase の API から直接触られないようにする（ポリシーは作らない）
alter table public.stores      enable row level security;
alter table public.profiles    enable row level security;
alter table public.products    enable row level security;
alter table public.orders      enable row level security;
alter table public.order_items enable row level security;

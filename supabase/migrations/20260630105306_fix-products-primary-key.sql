alter table "public"."products" drop constraint "products_pkey";

drop index if exists "public"."products_pkey";

CREATE UNIQUE INDEX products_pkey ON public.products USING btree (id);

alter table "public"."products" add constraint "products_pkey" PRIMARY KEY using index "products_pkey";
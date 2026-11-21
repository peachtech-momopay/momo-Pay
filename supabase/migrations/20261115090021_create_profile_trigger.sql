-- auth.users に1行増えたら、public.profiles にも同じ id で1行作る（role は既定値の 'user'）
-- サインアップ・Studio の Add user・seed.sql の insert のどれでも動く
-- 詳細は docs/database.md の profiles

create function public.handle_new_user()
returns trigger
language plpgsql
security definer          -- auth 側の権限で呼ばれても public.profiles に書けるようにする
set search_path = ''      -- security definer なので、別スキーマの同名テーブルを使わされないよう固定する
as $$
begin
  insert into public.profiles (id)
  values (new.id);
  return new;
end;
$$;

create trigger on_auth_user_created
  after insert on auth.users
  for each row execute function public.handle_new_user();

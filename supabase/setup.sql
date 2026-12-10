-- Report Tracker backend (Supabase / PostgreSQL)
-- Run this ONCE: Supabase dashboard -> SQL Editor -> New query -> paste -> Run.
-- Safe to re-run: it only creates what is missing.

-- ---------- tables ----------
create table if not exists public.profiles (
  id         uuid primary key references auth.users (id) on delete cascade,
  username   text not null check (username ~ '^[A-Za-z0-9._-]{3,24}$'),
  role       text not null default 'user',
  created_at timestamptz not null default now()
);
alter table public.profiles drop constraint if exists profiles_role_check;
alter table public.profiles add constraint profiles_role_check check (role in ('user', 'admin', 'super'));
create unique index if not exists profiles_username_lower on public.profiles (lower(username));

create table if not exists public.entries (
  id             bigint generated always as identity primary key,
  user_id        uuid not null default auth.uid() references auth.users (id) on delete cascade,
  entry_date     date not null,
  range_code     text not null check (range_code in ('A', 'B', 'C')),
  users_tracked  integer not null check (users_tracked between 1 and 100000),
  created_at     timestamptz not null default now()
);
create index if not exists entries_user_date on public.entries (user_id, entry_date);

-- ---------- helpers ----------
-- true when the logged-in user is an admin (security definer avoids recursive row-level security)
create or replace function public.is_admin()
returns boolean language sql stable security definer set search_path = public as $$
  select exists (select 1 from public.profiles where id = auth.uid() and role in ('admin', 'super'));
$$;

create or replace function public.is_super()
returns boolean language sql stable security definer set search_path = public as $$
  select exists (select 1 from public.profiles where id = auth.uid() and role = 'super');
$$;

-- lets people log in with their username instead of their email
create or replace function public.email_for_username(p_name text)
returns text language sql stable security definer set search_path = public, auth as $$
  select u.email::text from auth.users u join public.profiles p on p.id = u.id where lower(p.username) = lower(p_name) limit 1;
$$;

-- the super admin promotes / demotes people (user <-> admin); never themselves, never another super admin
create or replace function public.set_role(p_user uuid, p_role text)
returns void language plpgsql security definer set search_path = public as $$
begin
  if not public.is_super() then raise exception 'Only the super admin can change roles'; end if;
  if p_role not in ('user', 'admin') then raise exception 'Invalid role'; end if;
  if p_user = auth.uid() then raise exception 'You cannot change your own role'; end if;
  update public.profiles set role = p_role where id = p_user and role <> 'super';
end;
$$;

-- lets the sign-up form say "username taken" before creating the account
create or replace function public.username_available(p_name text)
returns boolean language sql stable security definer set search_path = public as $$
  select not exists (select 1 from public.profiles where lower(username) = lower(p_name));
$$;

-- every new account automatically gets a profile with the chosen username
create or replace function public.handle_new_user()
returns trigger language plpgsql security definer set search_path = public as $$
begin
  insert into public.profiles (id, username)
  values (new.id, coalesce(new.raw_user_meta_data ->> 'username', split_part(new.email, '@', 1)));
  return new;
end;
$$;

drop trigger if exists on_auth_user_created on auth.users;
create trigger on_auth_user_created
  after insert on auth.users
  for each row execute function public.handle_new_user();

-- ---------- security (row-level security) ----------
alter table public.profiles enable row level security;
alter table public.entries  enable row level security;

drop policy if exists "profiles: own row or admin" on public.profiles;
create policy "profiles: own row or admin" on public.profiles
  for select to authenticated using (id = auth.uid() or public.is_admin());

drop policy if exists "entries: read own or admin" on public.entries;
create policy "entries: read own or admin" on public.entries
  for select to authenticated using (user_id = auth.uid() or public.is_admin());

drop policy if exists "entries: add own" on public.entries;
create policy "entries: add own" on public.entries
  for insert to authenticated with check (user_id = auth.uid());

drop policy if exists "entries: delete own" on public.entries;
create policy "entries: delete own" on public.entries
  for delete to authenticated using (user_id = auth.uid());
-- (no update policy: entries are added or deleted, never edited; nobody can change roles from the app)

-- ---------- permissions ----------
revoke all on public.profiles, public.entries from anon;
grant select on public.profiles to authenticated;
grant select, insert, delete on public.entries to authenticated;
grant execute on function public.username_available(text) to anon, authenticated;
grant execute on function public.is_admin() to authenticated;
grant execute on function public.is_super() to authenticated;
grant execute on function public.set_role(uuid, text) to authenticated;
grant execute on function public.email_for_username(text) to anon, authenticated;
revoke execute on function public.set_role(uuid, text) from public, anon;
revoke execute on function public.is_super() from public, anon;

-- ---------- v1.8: super admin powers ----------
grant update on public.entries to authenticated;

-- (v1.11: admins and the super admin can add / edit / delete anyone's entries)
drop policy if exists "entries: super add any" on public.entries;
drop policy if exists "entries: super edit any" on public.entries;
drop policy if exists "entries: super delete any" on public.entries;
drop policy if exists "entries: admin add any" on public.entries;
create policy "entries: admin add any" on public.entries
  for insert to authenticated with check (public.is_admin());

drop policy if exists "entries: admin edit any" on public.entries;
create policy "entries: admin edit any" on public.entries
  for update to authenticated using (public.is_admin()) with check (public.is_admin());

drop policy if exists "entries: admin delete any" on public.entries;
create policy "entries: admin delete any" on public.entries
  for delete to authenticated using (public.is_admin());

create or replace function public.set_username(p_user uuid, p_name text)
returns void language plpgsql security definer set search_path = public as $$
begin
  if not public.is_super() then raise exception 'Only the super admin can rename users'; end if;
  if p_name !~ '^[A-Za-z0-9._-]{3,24}$' then raise exception 'Username: 3-24 letters, numbers, dot, dash or underscore.'; end if;
  update public.profiles set username = p_name where id = p_user;
end;
$$;

create or replace function public.delete_user(p_user uuid)
returns void language plpgsql security definer set search_path = public, auth as $$
begin
  if not public.is_super() then raise exception 'Only the super admin can delete users'; end if;
  if p_user = auth.uid() then raise exception 'You cannot delete your own account'; end if;
  if exists (select 1 from public.profiles where id = p_user and role = 'super') then raise exception 'You cannot delete a super admin'; end if;
  delete from auth.users where id = p_user;   -- profile and entries are removed by cascade
end;
$$;

revoke execute on function public.set_username(uuid, text) from public, anon;
revoke execute on function public.delete_user(uuid) from public, anon;
grant execute on function public.set_username(uuid, text) to authenticated;
grant execute on function public.delete_user(uuid) to authenticated;

-- ---------- make yourself SUPER ADMIN (run AFTER you sign up in the app) ----------
-- update public.profiles set role = 'super' where lower(username) = lower('YOUR_USERNAME');

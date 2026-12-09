-- Upgrade from v1.6 to v1.7 (super admin + login by username). Safe to run once or many times.
alter table public.profiles drop constraint if exists profiles_role_check;
alter table public.profiles add constraint profiles_role_check check (role in ('user', 'admin', 'super'));

create or replace function public.is_admin()
returns boolean language sql stable security definer set search_path = public as $$
  select exists (select 1 from public.profiles where id = auth.uid() and role in ('admin', 'super'));
$$;

create or replace function public.is_super()
returns boolean language sql stable security definer set search_path = public as $$
  select exists (select 1 from public.profiles where id = auth.uid() and role = 'super');
$$;

create or replace function public.email_for_username(p_name text)
returns text language sql stable security definer set search_path = public, auth as $$
  select u.email::text from auth.users u join public.profiles p on p.id = u.id where lower(p.username) = lower(p_name) limit 1;
$$;

create or replace function public.set_role(p_user uuid, p_role text)
returns void language plpgsql security definer set search_path = public as $$
begin
  if not public.is_super() then raise exception 'Only the super admin can change roles'; end if;
  if p_role not in ('user', 'admin') then raise exception 'Invalid role'; end if;
  if p_user = auth.uid() then raise exception 'You cannot change your own role'; end if;
  update public.profiles set role = p_role where id = p_user and role <> 'super';
end;
$$;

grant execute on function public.is_super() to authenticated;
grant execute on function public.set_role(uuid, text) to authenticated;
grant execute on function public.email_for_username(text) to anon, authenticated;
revoke execute on function public.set_role(uuid, text) from public, anon;
revoke execute on function public.is_super() from public, anon;

-- then make yourself super admin:
-- update public.profiles set role = 'super' where lower(username) = lower('usama');

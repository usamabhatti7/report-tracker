-- Upgrade to v1.8 (super admin can edit / delete other users' entries, rename and delete users).
-- Requires v1.7 to be installed first. Safe to run more than once.

grant update on public.entries to authenticated;

drop policy if exists "entries: super add any" on public.entries;
create policy "entries: super add any" on public.entries
  for insert to authenticated with check (public.is_super());

drop policy if exists "entries: super edit any" on public.entries;
create policy "entries: super edit any" on public.entries
  for update to authenticated using (public.is_super()) with check (public.is_super());

drop policy if exists "entries: super delete any" on public.entries;
create policy "entries: super delete any" on public.entries
  for delete to authenticated using (public.is_super());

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

-- Upgrade to v1.11: admins AND the super admin can add / edit / delete anyone's entries.
-- (Creating, renaming, deleting users and changing roles stays super admin only.)
-- Requires v1.8 to be installed first. Safe to run more than once.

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

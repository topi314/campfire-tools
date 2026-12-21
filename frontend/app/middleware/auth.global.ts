// Pages say what they need with definePageMeta({ auth: true }) or ({ admin: true }). Logged-out visitors go to the
// login page, which brings them back afterwards.
export default defineNuxtRouteMiddleware(async (to) => {
  const { ensure } = useAuth();
  const me = await ensure();

  if ((to.meta.auth || to.meta.admin) && !me.user) {
    return navigateTo({ path: "/login", query: { rd: to.fullPath } });
  }
  if (to.meta.admin && !me.admin) {
    throw createError({ statusCode: 403, statusMessage: "Only admins can open this page", fatal: false });
  }
});

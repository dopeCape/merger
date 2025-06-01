import Merger, { JWTAuthProvider } from '@merger/sdk';
import { NextResponse } from 'next/server';
import type { NextRequest } from 'next/server';

function isAuthenticated(request: NextRequest): boolean {
  const jwtCookie = request.cookies.get('JWT');
  return !!jwtCookie && jwtCookie.value !== '';
}

function getMergerClient(request: NextRequest) {
  const jwtCookie = request.cookies.get('JWT');
  if (!jwtCookie || !jwtCookie.value) {
    return null;
  }

  //TODO: make it a env
  return new Merger({
    url: "http://localhost:8080",
    authProvider: new JWTAuthProvider(() => jwtCookie.value)
  });
}

async function isUserOnboarded(request: NextRequest): Promise<boolean> {
  const onboardingStatusCookie = request.cookies.get('onboarding_status');
  if (onboardingStatusCookie) {
    try {
      const statusData = JSON.parse(onboardingStatusCookie.value);
      const isCacheValid = statusData.timestamp &&
        (Date.now() - statusData.timestamp < 5 * 60 * 1000);
      if (isCacheValid) {
        return statusData.isOnboarded;
      }
    } catch (e) {
      console.error('Error parsing onboarding status cookie:', e);
    }
  }

  const client = getMergerClient(request);
  if (!client) return false;

  try {
    const projects = await client.listProjects({ limit: 1 });
    return projects.items.length > 0;
  } catch (error) {
    console.error('Error checking onboarding status:', error);
    return false;
  }
}

async function getFirstProjectAndEnvironment(request: NextRequest): Promise<{ projectId: string, environmentId: string } | null> {
  const client = getMergerClient(request);
  if (!client) return null;

  try {
    const projects = await client.listProjects({ limit: 1 });
    if (projects.items.length === 0) return null;

    const projectId = projects.items[0].id;

    const environments = await client.projects(projectId).listEnvironments({ limit: 1 });
    if (environments.items.length === 0) {

      return { projectId, environmentId: "default" };
    }

    return {
      projectId,
      environmentId: environments.items[0].id
    };
  } catch (error) {
    console.error('Error fetching project/environment:', error);
    return null;
  }
}

export async function middleware(request: NextRequest) {
  const path = request.nextUrl.pathname;
  const isLoggedIn = isAuthenticated(request);

  const isAuthRoute = path === '/login' || path === '/signup';
  const isProjectRoute = path.startsWith('/project/');
  const isLegacyProtectedRoute = path.startsWith('/dashboard') ||
    path.startsWith('/profile') ||
    path.startsWith('/app');
  const isProtectedRoute = isProjectRoute || isLegacyProtectedRoute;
  const isOnboardingRoute = path.startsWith('/onboarding');
  const isRootRoute = path === '/';

  if (isLoggedIn && (isProtectedRoute || isOnboardingRoute || isRootRoute || isAuthRoute)) {
    const isOnboarded = await isUserOnboarded(request);
    const response = NextResponse.next();

    response.cookies.set({
      name: 'onboarding_status',
      value: JSON.stringify({
        isOnboarded,
        timestamp: Date.now()
      }),
      maxAge: 5 * 60,
      path: '/',
    });

    if (isOnboardingRoute && isOnboarded) {
      const firstProjectEnv = await getFirstProjectAndEnvironment(request);
      if (firstProjectEnv) {
        return NextResponse.redirect(
          new URL(`/project/${firstProjectEnv.projectId}/${firstProjectEnv.environmentId}`, request.url)
        );
      }
      return NextResponse.redirect(new URL('/dashboard', request.url));
    }

    if (isLegacyProtectedRoute && !isOnboarded) {
      return NextResponse.redirect(new URL('/onboarding', request.url));
    }

    if (isLegacyProtectedRoute && isOnboarded) {
      const firstProjectEnv = await getFirstProjectAndEnvironment(request);
      if (firstProjectEnv) {
        return NextResponse.redirect(
          new URL(`/project/${firstProjectEnv.projectId}/${firstProjectEnv.environmentId}`, request.url)
        );
      }
    }

    if (isAuthRoute || isRootRoute) {
      if (isOnboarded) {
        const firstProjectEnv = await getFirstProjectAndEnvironment(request);
        if (firstProjectEnv) {
          return NextResponse.redirect(
            new URL(`/project/${firstProjectEnv.projectId}/${firstProjectEnv.environmentId}`, request.url)
          );
        }
        // Fallback to legacy route if there was an error getting project/env
        return NextResponse.redirect(new URL('/dashboard', request.url));
      } else {
        return NextResponse.redirect(new URL('/onboarding', request.url));
      }
    }

    return response;
  }

  // Handle non-authenticated users
  if (isProtectedRoute && !isLoggedIn) {
    const url = new URL('/login', request.url);
    url.searchParams.set('callbackUrl', request.nextUrl.pathname);
    return NextResponse.redirect(url);
  }

  if (isOnboardingRoute && !isLoggedIn) {
    const url = new URL('/login', request.url);
    url.searchParams.set('callbackUrl', '/onboarding');
    return NextResponse.redirect(url);
  }

  if (isRootRoute && !isLoggedIn) {
    return NextResponse.redirect(new URL('/login', request.url));
  }

  return NextResponse.next();
}

export const config = {
  matcher: [
    '/((?!api|_next/static|_next/image|_next/data|favicon.ico|public).*)',
  ],
}

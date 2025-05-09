import { NextResponse } from 'next/server';
import type { NextRequest } from 'next/server';

function isAuthenticated(request: NextRequest): boolean {
  const jwtCookie = request.cookies.get('JWT');
  return !!jwtCookie && jwtCookie.value !== '';
}

export function middleware(request: NextRequest) {
  const path = request.nextUrl.pathname;

  const isLoggedIn = isAuthenticated(request);

  if (path.startsWith('/dashboard') || path.startsWith('/profile') || path.startsWith('/app')) {
    if (!isLoggedIn) {
      const url = new URL('/login', request.url);
      url.searchParams.set('callbackUrl', request.nextUrl.pathname);
      return NextResponse.redirect(url);
    }
  }

  if (path === '/login' || path === '/signup') {
    if (isLoggedIn) {
      return NextResponse.redirect(new URL('/dashboard', request.url));
    }
  }

  if (path === '/') {
    if (isLoggedIn) {
      return NextResponse.redirect(new URL('/dashboard', request.url));
    } else {
      return NextResponse.redirect(new URL('/login', request.url));
    }
  }

  return NextResponse.next();
}

export const config = {
  matcher: [
    '/((?!api|_next|static|public|favicon.ico|robots.txt).*)',
  ],
};

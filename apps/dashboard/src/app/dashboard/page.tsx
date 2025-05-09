"use client"
import ProtectedRoute from "@/components/ProtectedRoute";
import { useOnboardingRedirect } from "@/lib/hooks/useOnboarding";
export default function Page() {
  useOnboardingRedirect({
    mode: 'not-onboarded'
  });
  return <ProtectedRoute>
    <div>
      asdfasdfasdfasdf
    </div>
  </ProtectedRoute>
}

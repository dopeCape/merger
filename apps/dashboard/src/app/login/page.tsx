'use client'
import { AuthForm } from "@/components/login-form"
import { AnimatePresence } from "motion/react"
import { useAuthRedirect } from "@/lib/hooks/auth-hook"
import AuthRedirect from "@/components/AuthRedirect";
export default function LoginPage() {
  useAuthRedirect();
  return (
    <AuthRedirect>
      <div className="bg-background flex min-h-svh flex-col items-center justify-center gap-6 p-6 md:p-10">
        <div className="w-full max-w-sm">
          <AnimatePresence>
            <AuthForm type="login" />
          </AnimatePresence>
        </div>
      </div>
    </AuthRedirect>
  )
}

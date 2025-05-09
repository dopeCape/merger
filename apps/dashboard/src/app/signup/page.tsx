import AuthRedirect from "@/components/AuthRedirect"
import { AuthForm } from "@/components/login-form"

export default function LoginPage() {
  return (
    <AuthRedirect>
      <div className="bg-background flex min-h-svh flex-col items-center justify-center gap-6 p-6 md:p-10">
        <div className="w-full max-w-sm">
          <AuthForm type="signup" />
        </div>
      </div>
    </AuthRedirect>
  )
}

"use client"
//TODO:FIX ANY IN THIS FILE
import { LoaderCircle } from "lucide-react"
import { useForm } from "react-hook-form";
import { useState } from "react";
import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import Link from "next/link"
import config from "@/lib/config"
import * as motion from "motion/react-client"
import { MotionProps } from "motion/react"
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { useAuthRedirect, useLogin, useSignup } from "@/lib/hooks/auth-hook";

type AuthType = "login" | "signup"

const animationProps: MotionProps = {
  exit: {
    opacity: 0,
    y: "-10%"
  },
  animate: {
    filter: "blur(0px)",
    opacity: 1,
    scale: 1
  },
  initial: {
    filter: "blur(10px)",
    opacity: 0,
  },
  transition: {
    duration: 0.4,
    ease: "easeInOut"
  }
}

export function AuthForm({
  className,
  type,
  ...props
}: React.ComponentProps<"div"> & { type: AuthType }) {
  useAuthRedirect();

  const { login, isLoading: isLoginLoading } = useLogin();
  const { signup, isLoading: isSignupLoading } = useSignup();

  const isLoading = type === "login" ? isLoginLoading : isSignupLoading;

  const [apiError, setApiError] = useState<string | null>(null);
  const authSubText = type === "login" ? "Don't have an account ?" : "Already have an account ?"

  const loginSchema = z.object({
    email: z.string().email("Please enter a valid email address"),
    password: z.string().min(6, "Password must be at least 6 characters").max(10, "Password must be at most 10 characters"),
  });

  const signupSchema = z.object({
    email: z.string().email("Please enter a valid email address"),
    username: z.string().min(3, "Username must be at least 3 characters").max(10, "Username must be at most 10 characters"),
    password: z.string().min(6, "Password must be at least 6 characters").max(10, "Password must be at most 10 characters"),
    confirmPassword: z.string().min(6, "Password must be at least 6 characters").max(10, "Password must be at most 10 characters"),
  }).refine((data) => data.password === data.confirmPassword, {
    message: "Passwords don't match",
    path: ["confirmPassword"],
  });

  const formSchema = type === "login" ? loginSchema : signupSchema;
  type FormData = z.infer<typeof formSchema>;

  // Define proper types instead of using any
  interface LoginFormData {
    email: string;
    password: string;
  }

  interface SignupFormData extends LoginFormData {
    username: string;
    confirmPassword: string;
  }

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<FormData>({
    resolver: zodResolver(formSchema),
  });

  const onSubmit = async (data: FormData) => {
    setApiError(null);

    try {
      if (type === "login") {
        const loginData = data as LoginFormData;
        await login(loginData.email, loginData.password);
      } else {
        const signupData = data as SignupFormData;
        await signup(signupData.email, signupData.username, signupData.password);
      }
    } catch (error) {
      console.error("Authentication error:", error);
      setApiError(error instanceof Error ? error.message : "Authentication failed");
    }
  };

  return (
    <div className={cn("flex flex-col gap-6", className)} {...props}>
      <form onSubmit={handleSubmit(onSubmit)}>
        <motion.div className="flex flex-col gap-6" layout>
          <motion.div className="flex flex-col items-center gap-2"
            {...animationProps}
          >
            <h1 className="text-xl font-bold">Welcome to {config.APP_NAME}</h1>
            <div className="text-center text-sm">
              {authSubText}
              <Link href={`/${type === "login" ? "signup" : "login"}`} className="underline underline-offset-4 ml-1">
                {type === "login" ? "Sign up" : "Login"}
              </Link>
            </div>
          </motion.div>

          {apiError && (
            <motion.div className="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded" role="alert">
              <span className="block sm:inline">{apiError}</span>
            </motion.div>
          )}

          <div className="flex flex-col gap-6">
            <motion.div className="grid gap-3"
              {...animationProps}
            >
              <Label htmlFor="email">Email</Label>
              <Input
                id="email"
                type="email"
                placeholder="m@example.com"
                {...register("email")}
                aria-invalid={errors.email ? "true" : "false"}
              />
              {errors.email && (
                <p className="text-red-500 text-sm mt-1">{errors.email.message}</p>
              )}
            </motion.div>

            {type === "signup" && (
              <motion.div className="grid gap-3"
                {...animationProps}
              >
                <Label htmlFor="username">Username</Label>
                <Input
                  id="username"
                  type="text"
                  placeholder="Naruto uzumaki"
                  {...register("username" as keyof FormData)}
                  aria-invalid={(errors as any).username ? "true" : "false"}
                />
                {(errors as any).username && (
                  <p className="text-red-500 text-sm mt-1">{(errors as any).username.message}</p>
                )}
              </motion.div>
            )}

            <motion.div className="grid gap-3"
              {...animationProps}
              layoutId="pass-input"
            >
              <Label htmlFor="password">Password</Label>
              <Input
                id="password"
                type="password"
                placeholder="Password"
                {...register("password")}
                aria-invalid={errors.password ? "true" : "false"}
              />
              {errors.password && (
                <p className="text-red-500 text-sm mt-1">{errors.password.message}</p>
              )}
            </motion.div>

            {type === "signup" && (
              <motion.div className="grid gap-3"
                {...animationProps}
                layoutId="pass-confirm-input"
              >
                <Label htmlFor="confirmPassword">Confirm Password</Label>
                <Input
                  id="confirmPassword"
                  type="password"
                  placeholder="Confirm Password"
                  {...register("confirmPassword" as keyof FormData)}
                  aria-invalid={(errors as any).confirmPassword ? "true" : "false"}
                />
                {(errors as any).confirmPassword && (
                  <p className="text-red-500 text-sm mt-1">{(errors as any).confirmPassword.message}</p>
                )}
              </motion.div>
            )}

            <motion.div
              {...animationProps}
              className="cursor-pointer"
            >
              <Button
                type="submit"
                className="w-full cursor-pointer"
                disabled={isLoading}
              >
                {isLoading ? <LoaderCircle className="animate-spin" /> : type === "login" ? "Login" : "Sign up"}
              </Button>
            </motion.div>
          </div>
        </motion.div>
      </form>
    </div>
  )
}

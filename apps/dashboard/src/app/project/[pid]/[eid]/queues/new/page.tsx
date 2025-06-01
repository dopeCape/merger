"use client"

import { useState } from "react"
import { useRouter, useParams } from "next/navigation"
import { useMerger } from "@/lib/hooks/useMerger"
import { motion } from "framer-motion"
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "@/components/ui/card"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { useToast } from "@/components/ui/use-toast"
import { Loader2, ArrowLeft } from "lucide-react"
import ProtectedRoute from "@/components/ProtectedRoute"
import { z } from "zod"
import { zodResolver } from "@hookform/resolvers/zod"
import { useForm } from "react-hook-form"
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form"
import { Breadcrumb, BreadcrumbItem, BreadcrumbLink, BreadcrumbList, BreadcrumbPage, BreadcrumbSeparator } from "@/components/ui/breadcrumb"

// Animation properties
const animationProps = {
  exit: {
    opacity: 0,
    y: "-10%",
  },
  animate: {
    filter: "blur(0px)",
    opacity: 1,
    scale: 1,
  },
  initial: {
    filter: "blur(10px)",
    opacity: 0,
  },
  transition: {
    duration: 0.4,
    ease: "easeInOut",
  },
}

// Create form schema
const formSchema = z.object({
  name: z.string().min(1, "Queue name is required").max(50, "Queue name cannot exceed 50 characters"),
  priority: z.coerce.number().int().min(1, "Priority must be at least 1").max(100, "Priority cannot exceed 100"),
  concurrency: z.coerce.number().int().min(1, "Concurrency must be at least 1").max(100, "Concurrency cannot exceed 100"),
})

export default function NewQueuePage() {
  const { client } = useMerger()
  const router = useRouter()
  const params = useParams()
  const { toast } = useToast()
  const [isSubmitting, setIsSubmitting] = useState(false)
  const projectId = params.pid as string
  const environmentId = params.eid as string

  // Initialize form
  const form = useForm<z.infer<typeof formSchema>>({
    resolver: zodResolver(formSchema),
    defaultValues: {
      name: "",
      priority: 1,
      concurrency: 5,
    },
  })

  const onSubmit = async (values: z.infer<typeof formSchema>) => {
    if (!projectId || !environmentId) {
      toast({
        title: "Error",
        description: "Missing project or environment ID",
        variant: "destructive",
      })
      return
    }

    setIsSubmitting(true)
    try {
      await client?.projects(projectId)
        .environment(environmentId)
        .createQueue({
          name: values.name,
          priority: values.priority,
          concurrency: values.concurrency,
        })

      toast({
        title: "Success",
        description: `Queue "${values.name}" has been created`,
      })

      router.push(`/project/${projectId}/${environmentId}`)
    } catch (error) {
      console.error("Failed to create queue:", error)
      toast({
        title: "Error",
        description: "Failed to create queue. Please try again.",
        variant: "destructive",
      })
    } finally {
      setIsSubmitting(false)
    }
  }

  return (
    <ProtectedRoute>
      <motion.div
        className="flex-1 space-y-4 p-8 pt-6  mx-auto"
        {...animationProps}
      >
        <div className="mb-8">
          <Breadcrumb>
            <BreadcrumbList>
              <BreadcrumbItem>
                <BreadcrumbLink href={`/project/${projectId}/${environmentId}`}>Dashboard</BreadcrumbLink>
              </BreadcrumbItem>
              <BreadcrumbSeparator />
              <BreadcrumbItem>
                <BreadcrumbPage>New Queue</BreadcrumbPage>
              </BreadcrumbItem>
            </BreadcrumbList>
          </Breadcrumb>

          <div className="flex items-center justify-between mt-4">
            <h2 className="text-3xl font-bold tracking-tight">Create New Queue</h2>
            <Button
              variant="outline"
              size="sm"
              onClick={() => router.back()}
            >
              <ArrowLeft className="mr-2 h-4 w-4" />
              Back
            </Button>
          </div>
        </div>

        <Card className="max-w-3xl mx-auto">
          <CardHeader>
            <CardTitle>Queue Details</CardTitle>
            <CardDescription>
              Create a new queue to manage your tasks.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <Form {...form}>
              <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-6">
                <FormField
                  control={form.control}
                  name="name"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>Queue Name</FormLabel>
                      <FormControl>
                        <Input placeholder="e.g., default, high-priority" {...field} />
                      </FormControl>
                      <FormDescription>
                        A unique name to identify your queue
                      </FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                <div className="grid grid-cols-2 gap-4">
                  <FormField
                    control={form.control}
                    name="priority"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>Priority</FormLabel>
                        <FormControl>
                          <Input type="number" min="1" max="100" {...field} />
                        </FormControl>
                        <FormDescription>
                          Higher values = higher priority
                        </FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />

                  <FormField
                    control={form.control}
                    name="concurrency"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>Concurrency</FormLabel>
                        <FormControl>
                          <Input type="number" min="1" max="100" {...field} />
                        </FormControl>
                        <FormDescription>
                          How many tasks to process at once
                        </FormDescription>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </div>

                <Button type="submit" className="w-full" disabled={isSubmitting}>
                  {isSubmitting ? (
                    <>
                      <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                      Creating...
                    </>
                  ) : (
                    "Create Queue"
                  )}
                </Button>
              </form>
            </Form>
          </CardContent>
        </Card>
      </motion.div>
    </ProtectedRoute>
  )
}

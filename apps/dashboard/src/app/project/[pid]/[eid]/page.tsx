"use client"
import ProtectedRoute from "@/components/ProtectedRoute";
import { useOnboardingRedirect } from "@/lib/hooks/useOnboarding";
import { useEffect, useState } from "react"
import { motion } from "framer-motion"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { EnvironmentSwitcher } from "@/components/environment-switcher"
import { CreateTaskSheet } from "@/components/create-task-sheet"
import { Clock, Database, Loader2 } from "lucide-react"
import { useRouter } from "next/navigation"
import { useEnvironments } from "@/lib/context/environmentContext"
import { useProjects } from "@/lib/context/projectContext"
import { Skeleton } from "@/components/ui/skeleton"
import Merger, { CookieAuthProvider, Queue } from '@merger/sdk'
import { useMerger } from "@/lib/hooks/useMerger";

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



export default function DashboardPage() {
  useOnboardingRedirect({
    mode: 'not-onboarded'
  });

  const router = useRouter()
  const { client } = useMerger();
  const [isLoaded, setIsLoaded] = useState(false)
  const [queues, setQueues] = useState<Queue[]>([])
  const [isLoadingQueues, setIsLoadingQueues] = useState(true)
  const { selectedEnvironment } = useEnvironments()
  const { selectedProject } = useProjects()

  useEffect(() => {
    setIsLoaded(true)
  }, [])

  useEffect(() => {
    const fetchQueues = async () => {
      if (!selectedProject?.id || !selectedEnvironment?.id) return;

      setIsLoadingQueues(true)
      try {
        const queuesResponse = await client?.projects(selectedProject.id).environment(selectedEnvironment.id).listQueues()
        setQueues(queuesResponse?.items || [])
      } catch (error) {
        console.error("Failed to fetch queues:", error)
        setQueues([])
      } finally {
        setIsLoadingQueues(false)
      }
    }

    fetchQueues()
  }, [selectedProject?.id, selectedEnvironment?.id])

  return (
    <ProtectedRoute>
      <motion.div
        className="flex-1 space-y-4 p-8 pt-6 max-w-full"
        {...animationProps}
        animate={isLoaded ? animationProps.animate : animationProps.initial}
      >
        <div className="flex items-center justify-between space-y-2">
          <h2 className="text-3xl font-bold tracking-tight">Dashboard</h2>
          <div className="flex items-center space-x-2">
            <EnvironmentSwitcher path="" />
            <CreateTaskSheet />
            <button
              className="bg-primary text-primary-foreground hover:bg-primary/90 px-4 py-2 rounded w-full"
              onClick={() => router.push(`/project/${selectedProject?.id}/${selectedEnvironment?.id}/queues/new`)}
            >
              Create Queue
            </button>

          </div>
        </div>
        <Tabs defaultValue="overview" className="space-y-4">
          <TabsList>
            <TabsTrigger value="overview">Overview</TabsTrigger>
          </TabsList>
          <TabsContent value="overview" className="space-y-4">
            <h3 className="text-lg font-medium mt-8 mb-4">Your Queues</h3>
            {isLoadingQueues ? (
              // Skeleton Loading State
              <div className="grid gap-4 sm:grid-cols-1 md:grid-cols-2 lg:grid-cols-3">
                {[1, 2, 3].map((idx) => (
                  <Card key={idx} className="border-muted">
                    <CardHeader className="pb-2">
                      <Skeleton className="h-5 w-1/2" />
                      <Skeleton className="h-4 w-1/4 mt-1" />
                    </CardHeader>
                    <CardContent>
                      <div className="flex justify-between items-center">
                        <div>
                          <Skeleton className="h-4 w-16 mb-2" />
                          <Skeleton className="h-4 w-8" />
                        </div>
                        <div>
                          <Skeleton className="h-4 w-16 mb-2" />
                          <Skeleton className="h-4 w-8" />
                        </div>
                        <div>
                          <Skeleton className="h-4 w-16 mb-2" />
                          <Skeleton className="h-4 w-12" />
                        </div>
                      </div>
                    </CardContent>
                  </Card>
                ))}
              </div>
            ) : queues.length === 0 ? (
              // Empty State
              <Card className="p-8 text-center">
                <CardContent className="pt-6">
                  <Database className="h-12 w-12 mx-auto text-muted-foreground mb-4" />
                  <h3 className="text-lg font-medium mb-2">No Queues Found</h3>
                  <p className="text-muted-foreground mb-4">
                    You don't have any queues in this environment yet.
                  </p>
                  <button
                    className="bg-primary text-primary-foreground hover:bg-primary/90 px-4 py-2 rounded"
                    onClick={() => router.push(`/project/${selectedProject?.id}/${selectedEnvironment?.id}/queues/new`)}
                  >
                    Create Queue
                  </button>
                </CardContent>
              </Card>
            ) : (
              // Loaded Queues
              <div className="grid gap-4 sm:grid-cols-1 md:grid-cols-2 lg:grid-cols-3">
                {queues.map((queue, index) => (
                  <motion.div
                    key={queue.id}
                    initial={{ opacity: 0, y: 20 }}
                    animate={{ opacity: 1, y: 0 }}
                    transition={{ delay: 0.1 * index, duration: 0.4 }}
                    whileHover={{ scale: 1.02 }}
                    onClick={() => router.push(`/project/${selectedProject?.id}/${selectedEnvironment?.id}/queues/${queue.id}`)}
                  >
                    <Card className="border-destructive/20 hover:border-destructive/40 transition-colors cursor-pointer">
                      <CardHeader className="pb-2">
                        <CardTitle className="text-md font-medium">{queue.name}</CardTitle>
                        <CardDescription>
                          <span className="text-sm text-green-500 flex items-center">
                            <span className="h-2 w-2 rounded-full bg-green-500 inline-block mr-1"></span> Active
                          </span>
                        </CardDescription>
                      </CardHeader>
                      <CardContent>
                        <div className="flex justify-between items-center text-sm">
                          <div>
                            <p className="text-muted-foreground">Priority</p>
                            <p className="font-medium">{queue.priority || 1}</p>
                          </div>
                          <div>
                            <p className="text-muted-foreground">Concurrency</p>
                            <p className="font-medium">{queue.concurrency || 5}</p>
                          </div>
                          <div>
                            <p className="text-muted-foreground">Created</p>
                            <p className="font-medium">{new Date(queue.created_at).toLocaleDateString()}</p>
                          </div>
                        </div>
                      </CardContent>
                    </Card>
                  </motion.div>
                ))}
              </div>
            )}
          </TabsContent>
        </Tabs>
      </motion.div>
    </ProtectedRoute>
  )
}

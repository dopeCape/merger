"use client"
import ProtectedRoute from "@/components/ProtectedRoute";
import { useOnboardingRedirect } from "@/lib/hooks/useOnboarding";
import { useEffect, useState } from "react"
import { motion } from "framer-motion"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { EnvironmentSwitcher } from "@/components/environment-switcher"
import { CreateTaskSheet } from "@/components/create-task-sheet"
import { Clock, Database, PlayCircle } from "lucide-react"
import { useRouter } from "next/navigation"

const queues = [
  {
    id: "q1",
    name: "default",
    tasks: 45,
    pendingTasks: 5,
    processingRate: "120/min",
    status: "active",
  },
  {
    id: "q2",
    name: "high-priority",
    tasks: 12,
    pendingTasks: 2,
    processingRate: "60/min",
    status: "active",
  },
  {
    id: "q3",
    name: "low-priority",
    tasks: 78,
    pendingTasks: 15,
    processingRate: "30/min",
    status: "active",
  },
  {
    id: "q4",
    name: "scheduled",
    tasks: 23,
    pendingTasks: 0,
    processingRate: "10/min",
    status: "active",
  },
]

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
  const [isLoaded, setIsLoaded] = useState(false)

  useEffect(() => {
    setIsLoaded(true)
  }, [])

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
          </div>
        </div>
        <Tabs defaultValue="overview" className="space-y-4">
          <TabsList>
            <TabsTrigger value="overview">Overview</TabsTrigger>
          </TabsList>
          <TabsContent value="overview" className="space-y-4">
            <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
              <motion.div
                initial={{ opacity: 0, y: 20 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{ delay: 0.1, duration: 0.4 }}
              >
                <Card className="border-destructive/20 hover:border-destructive/40 transition-colors">
                  <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                    <CardTitle className="text-sm font-medium">Total Queues</CardTitle>
                    <Database className="h-4 w-4 text-destructive" />
                  </CardHeader>
                  <CardContent>
                    <div className="text-2xl font-bold">12</div>
                    <p className="text-xs text-muted-foreground">+2 from last month</p>
                  </CardContent>
                </Card>
              </motion.div>
              <motion.div
                initial={{ opacity: 0, y: 20 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{ delay: 0.2, duration: 0.4 }}
              >
                <Card className="border-destructive/20 hover:border-destructive/40 transition-colors">
                  <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                    <CardTitle className="text-sm font-medium">Active Tasks</CardTitle>
                    <Clock className="h-4 w-4 text-destructive" />
                  </CardHeader>
                  <CardContent>
                    <div className="text-2xl font-bold">132</div>
                    <p className="text-xs text-muted-foreground">+22% from last week</p>
                  </CardContent>
                </Card>
              </motion.div>
              <motion.div
                initial={{ opacity: 0, y: 20 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{ delay: 0.3, duration: 0.4 }}
              >
                <Card className="border-destructive/20 hover:border-destructive/40 transition-colors">
                  <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                    <CardTitle className="text-sm font-medium">Executions Today</CardTitle>
                    <PlayCircle className="h-4 w-4 text-destructive" />
                  </CardHeader>
                  <CardContent>
                    <div className="text-2xl font-bold">2,345</div>
                    <p className="text-xs text-muted-foreground">+12% from yesterday</p>
                  </CardContent>
                </Card>
              </motion.div>
              <motion.div
                initial={{ opacity: 0, y: 20 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{ delay: 0.4, duration: 0.4 }}
              >
                <Card className="border-destructive/20 hover:border-destructive/40 transition-colors">
                  <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                    <CardTitle className="text-sm font-medium">Error Rate</CardTitle>
                    <div className="flex items-center justify-center h-4 w-4 rounded-full bg-destructive/10 text-destructive">
                      <span className="text-xs font-medium">%</span>
                    </div>
                  </CardHeader>
                  <CardContent>
                    <div className="text-2xl font-bold">0.8%</div>
                    <p className="text-xs text-muted-foreground">-0.2% from last week</p>
                  </CardContent>
                </Card>
              </motion.div>
            </div>

            <h3 className="text-lg font-medium mt-8 mb-4">Current Queues</h3>
            <div className="grid gap-4 sm:grid-cols-1 md:grid-cols-2 lg:grid-cols-3">
              {queues.map((queue, index) => (
                <motion.div
                  key={queue.id}
                  initial={{ opacity: 0, y: 20 }}
                  animate={{ opacity: 1, y: 0 }}
                  transition={{ delay: 0.1 * index, duration: 0.4 }}
                  whileHover={{ scale: 1.02 }}
                  onClick={() => router.push(`/queues/${queue.id}`)}
                >
                  <Card className="border-destructive/20 hover:border-destructive/40 transition-colors cursor-pointer">
                    <CardHeader className="pb-2">
                      <CardTitle className="text-md font-medium">{queue.name}</CardTitle>
                      <CardDescription>
                        {queue.status === "active" ? (
                          <span className="text-sm text-green-500 flex items-center">
                            <span className="h-2 w-2 rounded-full bg-green-500 inline-block mr-1"></span> Active
                          </span>
                        ) : (
                          <span className="text-sm text-muted-foreground">Paused</span>
                        )}
                      </CardDescription>
                    </CardHeader>
                    <CardContent>
                      <div className="flex justify-between items-center text-sm">
                        <div>
                          <p className="text-muted-foreground">Tasks</p>
                          <p className="font-medium">{queue.tasks}</p>
                        </div>
                        <div>
                          <p className="text-muted-foreground">Pending</p>
                          <p className="font-medium">{queue.pendingTasks}</p>
                        </div>
                        <div>
                          <p className="text-muted-foreground">Rate</p>
                          <p className="font-medium">{queue.processingRate}</p>
                        </div>
                      </div>
                    </CardContent>
                  </Card>
                </motion.div>
              ))}
            </div>
          </TabsContent>
        </Tabs>
      </motion.div>
    </ProtectedRoute>
  )
}

"use client"

import { useEffect, useState } from "react"
import { useRouter } from "next/navigation"
import { motion } from "framer-motion"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import { ChevronLeft, Clock, MoreHorizontal, RefreshCw } from "lucide-react"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"

// Dummy data for executions
const executions = [
  {
    id: "e1",
    taskId: "t1",
    startTime: "2023-05-10T10:45:00",
    duration: "1.2s",
    status: "completed",
  },
  {
    id: "e2",
    taskId: "t2",
    startTime: "2023-05-10T09:30:00",
    duration: "45.8s",
    status: "completed",
  },
  {
    id: "e3",
    taskId: "t1",
    startTime: "2023-05-10T10:30:00",
    duration: "3.5s",
    status: "running",
  },
  {
    id: "e4",
    taskId: "t1",
    startTime: "2023-05-10T10:40:00",
    duration: "0.8s",
    status: "completed",
  },
  {
    id: "e5",
    taskId: "t3",
    startTime: "2023-05-09T02:00:00",
    duration: "120.5s",
    status: "completed",
  },
  {
    id: "e6",
    taskId: "t3",
    startTime: "2023-05-10T04:00:00",
    duration: "75.2s",
    status: "failed",
  },
  {
    id: "e7",
    taskId: "t1",
    startTime: "2023-05-10T10:30:00",
    duration: "1.5s",
    status: "completed",
  },
]

// Task data lookup
const tasks = {
  t1: {
    id: "t1",
    name: "process-payments",
    queue: "high-priority",
    type: "task",
    lastRun: "2 minutes ago",
    status: "completed",
    executions: 245,
    description: "Process pending payment transactions",
    created: "2023-03-15",
    createdBy: "admin@example.com",
  },
  t2: {
    id: "t2",
    name: "generate-reports",
    queue: "default",
    type: "cron",
    lastRun: "1 hour ago",
    status: "scheduled",
    executions: 56,
    description: "Generate daily reports and summaries",
    created: "2023-04-10",
    createdBy: "system",
  },
  t3: {
    id: "t3",
    name: "sync-inventory",
    queue: "default",
    type: "task",
    lastRun: "15 minutes ago",
    status: "running",
    executions: 123,
    description: "Synchronize inventory with external systems",
    created: "2023-02-28",
    createdBy: "admin@example.com",
  },
  t4: {
    id: "t4",
    name: "send-notifications",
    queue: "notifications",
    type: "task",
    lastRun: "5 minutes ago",
    status: "completed",
    executions: 1245,
    description: "Send email and push notifications to users",
    created: "2023-01-15",
    createdBy: "system",
  },
}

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

export default function TaskDetailPage({ params }: { params: { id: string } }) {
  const router = useRouter()
  const [isLoaded, setIsLoaded] = useState(false)
  const taskId = params.id
  const task = tasks[taskId as keyof typeof tasks]

  // Filter executions for this task
  const taskExecutions = executions.filter((execution) => execution.taskId === taskId)

  useEffect(() => {
    setIsLoaded(true)
  }, [])

  const handleBack = () => {
    router.push("/tasks")
  }

  if (!task) {
    return (
      <div className="flex-1 p-8">
        <Button variant="ghost" onClick={handleBack} className="mb-4">
          <ChevronLeft className="mr-2 h-4 w-4" />
          Back to Tasks
        </Button>
        <div className="text-center py-12">
          <h2 className="text-xl font-semibold">Task not found</h2>
          <p className="text-muted-foreground mt-2">The task you're looking for doesn't exist.</p>
        </div>
      </div>
    )
  }

  return (
    <motion.div
      className="flex-1 space-y-4 p-8 pt-6"
      {...animationProps}
      animate={isLoaded ? animationProps.animate : animationProps.initial}
    >
      <div className="flex items-center space-x-2 mb-4">
        <Button variant="ghost" onClick={handleBack} className="hover:bg-background">
          <ChevronLeft className="mr-2 h-4 w-4" />
          Back to Tasks
        </Button>
      </div>

      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-3xl font-bold tracking-tight">{task.name}</h2>
          <p className="text-muted-foreground">{task.description}</p>
        </div>
        <Button variant="outline">
          <Clock className="mr-2 h-4 w-4" />
          Run Now
        </Button>
      </div>

      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.1, duration: 0.4 }}
        >
          <Card className="border-destructive/20">
            <CardHeader className="pb-2">
              <CardTitle className="text-sm font-medium">Queue</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-medium">{task.queue}</div>
            </CardContent>
          </Card>
        </motion.div>
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.2, duration: 0.4 }}
        >
          <Card className="border-destructive/20">
            <CardHeader className="pb-2">
              <CardTitle className="text-sm font-medium">Type</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-medium">{task.type}</div>
            </CardContent>
          </Card>
        </motion.div>
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.3, duration: 0.4 }}
        >
          <Card className="border-destructive/20">
            <CardHeader className="pb-2">
              <CardTitle className="text-sm font-medium">Status</CardTitle>
            </CardHeader>
            <CardContent>
              <Badge
                className="text-base font-medium px-3 py-1"
                variant={
                  task.status === "completed"
                    ? "outline"
                    : task.status === "running"
                      ? "default"
                      : task.status === "failed"
                        ? "destructive"
                        : "secondary"
                }
              >
                {task.status}
              </Badge>
            </CardContent>
          </Card>
        </motion.div>
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.4, duration: 0.4 }}
        >
          <Card className="border-destructive/20">
            <CardHeader className="pb-2">
              <CardTitle className="text-sm font-medium">Total Executions</CardTitle>
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-medium">{task.executions}</div>
            </CardContent>
          </Card>
        </motion.div>
      </div>

      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ delay: 0.5, duration: 0.4 }}
      >
        <Card className="border-destructive/20">
          <CardHeader className="flex flex-row items-center justify-between">
            <div>
              <CardTitle>Execution History</CardTitle>
              <CardDescription>Recent executions of this task</CardDescription>
            </div>
            <Button variant="outline" size="sm">
              <RefreshCw className="mr-2 h-4 w-4" />
              Refresh
            </Button>
          </CardHeader>
          <CardContent>
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Execution ID</TableHead>
                  <TableHead>Start Time</TableHead>
                  <TableHead>Duration</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead className="text-right">Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {taskExecutions.length > 0 ? (
                  taskExecutions.map((execution) => (
                    <TableRow key={execution.id}>
                      <TableCell className="font-medium">{execution.id}</TableCell>
                      <TableCell>{new Date(execution.startTime).toLocaleString()}</TableCell>
                      <TableCell>{execution.duration}</TableCell>
                      <TableCell>
                        <Badge
                          variant={
                            execution.status === "completed"
                              ? "outline"
                              : execution.status === "running"
                                ? "default"
                                : execution.status === "failed"
                                  ? "destructive"
                                  : "secondary"
                          }
                        >
                          {execution.status}
                        </Badge>
                      </TableCell>
                      <TableCell className="text-right">
                        <DropdownMenu>
                          <DropdownMenuTrigger asChild>
                            <Button variant="ghost" className="h-8 w-8 p-0">
                              <span className="sr-only">Open menu</span>
                              <MoreHorizontal className="h-4 w-4" />
                            </Button>
                          </DropdownMenuTrigger>
                          <DropdownMenuContent align="end">
                            <DropdownMenuLabel>Actions</DropdownMenuLabel>
                            <DropdownMenuItem>View Details</DropdownMenuItem>
                            <DropdownMenuItem>View Logs</DropdownMenuItem>
                            <DropdownMenuSeparator />
                            <DropdownMenuItem>Retry Execution</DropdownMenuItem>
                          </DropdownMenuContent>
                        </DropdownMenu>
                      </TableCell>
                    </TableRow>
                  ))
                ) : (
                  <TableRow>
                    <TableCell colSpan={5} className="h-24 text-center">
                      No executions found for this task
                    </TableCell>
                  </TableRow>
                )}
              </TableBody>
            </Table>
          </CardContent>
        </Card>
      </motion.div>
    </motion.div>
  )
}

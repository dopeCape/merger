"use client"

import { useEffect, useState } from "react"
import { useRouter } from "next/navigation"
import { motion } from "framer-motion"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { EnvironmentSwitcher } from "@/components/environment-switcher"
import { CreateTaskSheet } from "@/components/create-task-sheet"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import { ChevronLeft, MoreHorizontal } from "lucide-react"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"

const tasks = [
  {
    id: "t1",
    name: "process-payments",
    queue: "high-priority",
    type: "task",
    lastRun: "2 minutes ago",
    status: "completed",
    executions: 245,
  },
  {
    id: "t2",
    name: "generate-reports",
    queue: "default",
    type: "cron",
    lastRun: "1 hour ago",
    status: "scheduled",
    executions: 56,
  },
  {
    id: "t3",
    name: "sync-inventory",
    queue: "default",
    type: "task",
    lastRun: "15 minutes ago",
    status: "running",
    executions: 123,
  },
  {
    id: "t4",
    name: "send-notifications",
    queue: "notifications",
    type: "task",
    lastRun: "5 minutes ago",
    status: "completed",
    executions: 1245,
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

// Queues lookup
const queues = {
  q1: {
    id: "q1",
    name: "default",
    description: "Default processing queue",
  },
  q2: {
    id: "q2",
    name: "high-priority",
    description: "High priority tasks queue",
  },
  q3: {
    id: "q3",
    name: "low-priority",
    description: "Low priority background tasks",
  },
  q4: {
    id: "q4",
    name: "scheduled",
    description: "Scheduled jobs and recurring tasks",
  },
}

export default function QueueDetailClient({ queueId }: { queueId: string }) {
  const router = useRouter()
  const [isLoaded, setIsLoaded] = useState(false)
  const queue = queues[queueId as keyof typeof queues]

  const queueTasks = tasks.filter((task) => task.queue === queue?.name)

  useEffect(() => {
    setIsLoaded(true)
  }, [])

  const handleBack = () => {
    router.push("/queues")
  }

  if (!queue) {
    return (
      <div className="flex-1 p-8">
        <Button variant="ghost" onClick={handleBack} className="mb-4">
          <ChevronLeft className="mr-2 h-4 w-4" />
          Back to Queues
        </Button>
        <div className="text-center py-12">
          <h2 className="text-xl font-semibold">Queue not found</h2>
          <p className="text-muted-foreground mt-2">The queue you're looking for doesn't exist.</p>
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
          Back to Queues
        </Button>
      </div>

      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-3xl font-bold tracking-tight">{queue.name}</h2>
          <p className="text-muted-foreground">{queue.description}</p>
        </div>
        <div className="flex items-center space-x-2">
          <CreateTaskSheet />
        </div>
      </div>

      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ delay: 0.2, duration: 0.4 }}
      >
        <Card className="border-destructive/20">
          <CardHeader>
            <CardTitle>Tasks & Crons</CardTitle>
            <CardDescription>Tasks and cron jobs in the {queue.name} queue</CardDescription>
          </CardHeader>
          <CardContent>
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Name</TableHead>
                  <TableHead>Type</TableHead>
                  <TableHead>Last Run</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead>Executions</TableHead>
                  <TableHead className="text-right">Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {queueTasks.length > 0 ? (
                  queueTasks.map((task) => (
                    <TableRow
                      key={task.id}
                      className="cursor-pointer hover:bg-muted/50"
                      onClick={() => router.push(`/tasks/${task.id}`)}
                    >
                      <TableCell className="font-medium">{task.name}</TableCell>
                      <TableCell>
                        <Badge variant="outline">{task.type}</Badge>
                      </TableCell>
                      <TableCell>{task.lastRun}</TableCell>
                      <TableCell>
                        <Badge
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
                      </TableCell>
                      <TableCell>{task.executions}</TableCell>
                      <TableCell className="text-right" onClick={(e) => e.stopPropagation()}>
                        <DropdownMenu>
                          <DropdownMenuTrigger asChild>
                            <Button variant="ghost" className="h-8 w-8 p-0">
                              <span className="sr-only">Open menu</span>
                              <MoreHorizontal className="h-4 w-4" />
                            </Button>
                          </DropdownMenuTrigger>
                          <DropdownMenuContent align="end">
                            <DropdownMenuLabel>Actions</DropdownMenuLabel>
                            <DropdownMenuItem onClick={() => router.push(`/tasks/${task.id}`)}>
                              View Details
                            </DropdownMenuItem>
                            <DropdownMenuItem>View Executions</DropdownMenuItem>
                            <DropdownMenuSeparator />
                            <DropdownMenuItem>Run Now</DropdownMenuItem>
                            <DropdownMenuItem>Edit Task</DropdownMenuItem>
                            <DropdownMenuSeparator />
                            <DropdownMenuItem className="text-destructive">Delete Task</DropdownMenuItem>
                          </DropdownMenuContent>
                        </DropdownMenu>
                      </TableCell>
                    </TableRow>
                  ))
                ) : (
                  <TableRow>
                    <TableCell colSpan={6} className="h-24 text-center">
                      No tasks found in this queue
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

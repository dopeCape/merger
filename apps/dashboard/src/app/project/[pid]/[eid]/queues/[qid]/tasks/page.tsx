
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
import { MoreHorizontal } from "lucide-react"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"

// Dummy data for tasks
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
  {
    id: "t5",
    name: "cleanup-data",
    queue: "low-priority",
    type: "cron",
    lastRun: "1 day ago",
    status: "scheduled",
    executions: 32,
  },
  {
    id: "t6",
    name: "backup-database",
    queue: "scheduled",
    type: "cron",
    lastRun: "6 hours ago",
    status: "failed",
    executions: 98,
  },
]

// Dummy data for crons
const crons = [
  {
    id: "c1",
    name: "generate-reports",
    queue: "default",
    schedule: "Every day at 00:00",
    nextRun: "Tomorrow at 00:00",
    status: "scheduled",
    executions: 56,
  },
  {
    id: "c2",
    name: "cleanup-data",
    queue: "low-priority",
    schedule: "Every Sunday at 02:00",
    nextRun: "Sunday at 02:00",
    status: "scheduled",
    executions: 32,
  },
  {
    id: "c3",
    name: "backup-database",
    queue: "scheduled",
    schedule: "Every 6 hours",
    nextRun: "In 2 hours",
    status: "scheduled",
    executions: 98,
  },
  {
    id: "c4",
    name: "send-weekly-digest",
    queue: "notifications",
    schedule: "Every Monday at 09:00",
    nextRun: "Monday at 09:00",
    status: "scheduled",
    executions: 45,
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

export default function TasksPage() {
  const router = useRouter()
  const [isLoaded, setIsLoaded] = useState(false)

  useEffect(() => {
    setIsLoaded(true)
  }, [])

  return (
    <motion.div
      className="flex-1 space-y-4 p-8 pt-6"
      {...animationProps}
      animate={isLoaded ? animationProps.animate : animationProps.initial}
    >
      <div className="flex items-center justify-between space-y-2">
        <h2 className="text-3xl font-bold tracking-tight">Tasks & Crons</h2>
        <div className="flex items-center space-x-2">
          <EnvironmentSwitcher />
          <CreateTaskSheet />
        </div>
      </div>

      <Tabs defaultValue="tasks" className="space-y-4">
        <TabsList>
          <TabsTrigger value="tasks">Tasks</TabsTrigger>
          <TabsTrigger value="crons">Cron Jobs</TabsTrigger>
        </TabsList>

        <TabsContent value="tasks">
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ delay: 0.2, duration: 0.4 }}
          >
            <Card className="border-destructive/20">
              <CardHeader>
                <CardTitle>All Tasks</CardTitle>
                <CardDescription>View and manage your one-time tasks</CardDescription>
              </CardHeader>
              <CardContent>
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>Name</TableHead>
                      <TableHead>Queue</TableHead>
                      <TableHead>Last Run</TableHead>
                      <TableHead>Status</TableHead>
                      <TableHead>Executions</TableHead>
                      <TableHead className="text-right">Actions</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {tasks
                      .filter((t) => t.type === "task")
                      .map((task) => (
                        <TableRow
                          key={task.id}
                          className="cursor-pointer hover:bg-muted/50"
                          onClick={() => router.push(`/tasks/${task.id}`)}
                        >
                          <TableCell className="font-medium">{task.name}</TableCell>
                          <TableCell>{task.queue}</TableCell>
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
                      ))}
                  </TableBody>
                </Table>
              </CardContent>
            </Card>
          </motion.div>
        </TabsContent>

        <TabsContent value="crons">
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ delay: 0.2, duration: 0.4 }}
          >
            <Card className="border-destructive/20">
              <CardHeader>
                <CardTitle>All Cron Jobs</CardTitle>
                <CardDescription>View and manage your scheduled cron jobs</CardDescription>
              </CardHeader>
              <CardContent>
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>Name</TableHead>
                      <TableHead>Queue</TableHead>
                      <TableHead>Schedule</TableHead>
                      <TableHead>Next Run</TableHead>
                      <TableHead>Status</TableHead>
                      <TableHead>Executions</TableHead>
                      <TableHead className="text-right">Actions</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {crons.map((cron) => (
                      <TableRow
                        key={cron.id}
                        className="cursor-pointer hover:bg-muted/50"
                        onClick={() => router.push(`/tasks/${cron.id}`)}
                      >
                        <TableCell className="font-medium">{cron.name}</TableCell>
                        <TableCell>{cron.queue}</TableCell>
                        <TableCell>{cron.schedule}</TableCell>
                        <TableCell>{cron.nextRun}</TableCell>
                        <TableCell>
                          <Badge
                            variant={
                              cron.status === "scheduled"
                                ? "secondary"
                                : cron.status === "running"
                                  ? "default"
                                  : cron.status === "failed"
                                    ? "destructive"
                                    : "outline"
                            }
                          >
                            {cron.status}
                          </Badge>
                        </TableCell>
                        <TableCell>{cron.executions}</TableCell>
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
                              <DropdownMenuItem onClick={() => router.push(`/tasks/${cron.id}`)}>
                                View Details
                              </DropdownMenuItem>
                              <DropdownMenuItem>View Executions</DropdownMenuItem>
                              <DropdownMenuSeparator />
                              <DropdownMenuItem>Run Now</DropdownMenuItem>
                              <DropdownMenuItem>Edit Schedule</DropdownMenuItem>
                              <DropdownMenuItem>Pause Cron</DropdownMenuItem>
                              <DropdownMenuSeparator />
                              <DropdownMenuItem className="text-destructive">Delete Cron</DropdownMenuItem>
                            </DropdownMenuContent>
                          </DropdownMenu>
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>
              </CardContent>
            </Card>
          </motion.div>
        </TabsContent>
      </Tabs>
    </motion.div>
  )
}

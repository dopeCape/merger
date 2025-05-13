
"use client"

import { useEffect, useState } from "react"
import { useRouter } from "next/navigation"
import { motion } from "framer-motion"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { EnvironmentSwitcher } from "@/components/environment-switcher"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import { MoreHorizontal, Plus } from 'lucide-react'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"

// Dummy data for queues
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
  {
    id: "q5",
    name: "notifications",
    tasks: 56,
    pendingTasks: 8,
    processingRate: "45/min",
    status: "active",
  },
  {
    id: "q6",
    name: "reports",
    tasks: 9,
    pendingTasks: 1,
    processingRate: "5/min",
    status: "paused",
  },
]

// Animation properties
const animationProps = {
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
};

export default function QueuesPage() {
  const router = useRouter();
  const [isLoaded, setIsLoaded] = useState(false);

  useEffect(() => {
    setIsLoaded(true);
  }, []);

  return (
    <motion.div
      className="flex-1 space-y-4 p-8 pt-6"
      {...animationProps}
      animate={isLoaded ? animationProps.animate : animationProps.initial}
    >
      <div className="flex items-center justify-between space-y-2">
        <h2 className="text-3xl font-bold tracking-tight">Queues</h2>
        <div className="flex items-center space-x-2">
          <EnvironmentSwitcher path="queues" />
          <Button>
            <Plus className="mr-2 h-4 w-4" />
            Create Queue
          </Button>
        </div>
      </div>

      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ delay: 0.2, duration: 0.4 }}
      >
        <Card className="border-destructive/20">
          <CardHeader>
            <CardTitle>All Queues</CardTitle>
            <CardDescription>Manage and monitor your queues across environments</CardDescription>
          </CardHeader>
          <CardContent>
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Name</TableHead>
                  <TableHead>Tasks</TableHead>
                  <TableHead>Pending</TableHead>
                  <TableHead>Processing Rate</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead className="text-right">Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {queues.map((queue) => (
                  <TableRow
                    key={queue.id}
                    className="cursor-pointer hover:bg-muted/50"
                    onClick={() => router.push(`/queues/${queue.id}`)}
                  >
                    <TableCell className="font-medium">{queue.name}</TableCell>
                    <TableCell>{queue.tasks}</TableCell>
                    <TableCell>{queue.pendingTasks}</TableCell>
                    <TableCell>{queue.processingRate}</TableCell>
                    <TableCell>
                      <Badge variant={queue.status === "active" ? "outline" : "secondary"}>
                        {queue.status}
                      </Badge>
                    </TableCell>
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
                          <DropdownMenuItem onClick={() => router.push(`/queues/${queue.id}`)}>
                            View Details
                          </DropdownMenuItem>
                          <DropdownMenuItem>View Tasks</DropdownMenuItem>
                          <DropdownMenuSeparator />
                          <DropdownMenuItem>Pause Queue</DropdownMenuItem>
                          <DropdownMenuItem>Purge Queue</DropdownMenuItem>
                          <DropdownMenuSeparator />
                          <DropdownMenuItem className="text-destructive">Delete Queue</DropdownMenuItem>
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
    </motion.div>
  )
}

import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { EnvironmentSwitcher } from "@/components/environment-switcher"
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table"
import { Badge } from "@/components/ui/badge"
import { MoreHorizontal, RefreshCw } from "lucide-react"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Input } from "@/components/ui/input"

// Dummy data for executions
const executions = [
  {
    id: "e1",
    taskName: "process-payments",
    queue: "high-priority",
    startTime: "2023-05-10T10:45:00",
    duration: "1.2s",
    status: "completed",
  },
  {
    id: "e2",
    taskName: "generate-reports",
    queue: "default",
    startTime: "2023-05-10T09:30:00",
    duration: "45.8s",
    status: "completed",
  },
  {
    id: "e3",
    taskName: "sync-inventory",
    queue: "default",
    startTime: "2023-05-10T10:30:00",
    duration: "3.5s",
    status: "running",
  },
  {
    id: "e4",
    taskName: "send-notifications",
    queue: "notifications",
    startTime: "2023-05-10T10:40:00",
    duration: "0.8s",
    status: "completed",
  },
  {
    id: "e5",
    taskName: "cleanup-data",
    queue: "low-priority",
    startTime: "2023-05-09T02:00:00",
    duration: "120.5s",
    status: "completed",
  },
  {
    id: "e6",
    taskName: "backup-database",
    queue: "scheduled",
    startTime: "2023-05-10T04:00:00",
    duration: "75.2s",
    status: "failed",
  },
  {
    id: "e7",
    taskName: "process-payments",
    queue: "high-priority",
    startTime: "2023-05-10T10:30:00",
    duration: "1.5s",
    status: "completed",
  },
  {
    id: "e8",
    taskName: "send-notifications",
    queue: "notifications",
    startTime: "2023-05-10T10:35:00",
    duration: "0.7s",
    status: "completed",
  },
]

export default function ExecutionsPage() {
  return (
    <div className="flex-1 space-y-4 p-8 pt-6">
      <div className="flex items-center justify-between space-y-2">
        <h2 className="text-3xl font-bold tracking-tight">Executions</h2>
        <div className="flex items-center space-x-2">
          <EnvironmentSwitcher />
          <Button variant="outline">
            <RefreshCw className="mr-2 h-4 w-4" />
            Refresh
          </Button>
        </div>
      </div>

      <div className="flex items-center space-x-2">
        <Input placeholder="Filter executions..." className="max-w-sm" />
      </div>

      <Card className="border-destructive/20">
        <CardHeader>
          <CardTitle>Recent Executions</CardTitle>
          <CardDescription>View the execution history of your tasks and cron jobs</CardDescription>
        </CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Task</TableHead>
                <TableHead>Queue</TableHead>
                <TableHead>Start Time</TableHead>
                <TableHead>Duration</TableHead>
                <TableHead>Status</TableHead>
                <TableHead className="text-right">Actions</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {executions.map((execution) => (
                <TableRow key={execution.id}>
                  <TableCell className="font-medium">{execution.taskName}</TableCell>
                  <TableCell>{execution.queue}</TableCell>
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
              ))}
            </TableBody>
          </Table>
        </CardContent>
      </Card>
    </div>
  )
}

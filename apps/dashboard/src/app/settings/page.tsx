"use client"

import { useEffect, useState } from "react"
import { motion } from "framer-motion"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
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
import { CreateApiKeySheet } from "@/components/create-api-key-sheet"

// Dummy data for API keys
const apiKeys = [
  {
    id: "k1",
    name: "Production API Key",
    environment: "production",
    created: "2023-04-15",
    expires: "2024-04-15",
    lastUsed: "2 minutes ago",
  },
  {
    id: "k2",
    name: "Development API Key",
    environment: "development",
    created: "2023-04-20",
    expires: "2024-04-20",
    lastUsed: "1 hour ago",
  },
  {
    id: "k3",
    name: "Staging API Key",
    environment: "staging",
    created: "2023-04-25",
    expires: "2024-04-25",
    lastUsed: "3 days ago",
  },
  {
    id: "k4",
    name: "CI/CD Pipeline",
    environment: "development",
    created: "2023-05-01",
    expires: "2024-05-01",
    lastUsed: "12 hours ago",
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

export default function SettingsPage() {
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
        <h2 className="text-3xl font-bold tracking-tight">Settings</h2>
      </div>

      <Tabs defaultValue="api-keys" className="space-y-4">
        <TabsList>
          <TabsTrigger value="api-keys">API Keys</TabsTrigger>
          <TabsTrigger value="general">General</TabsTrigger>
          <TabsTrigger value="notifications">Notifications</TabsTrigger>
        </TabsList>

        <TabsContent value="api-keys">
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ delay: 0.2, duration: 0.4 }}
          >
            <Card className="border-destructive/20">
              <CardHeader className="flex flex-row items-center justify-between space-y-0">
                <div>
                  <CardTitle>API Keys</CardTitle>
                  <CardDescription>Manage API keys for accessing your queue system</CardDescription>
                </div>
                <CreateApiKeySheet />
              </CardHeader>
              <CardContent>
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead>Name</TableHead>
                      <TableHead>Environment</TableHead>
                      <TableHead>Created</TableHead>
                      <TableHead>Expires</TableHead>
                      <TableHead>Last Used</TableHead>
                      <TableHead className="text-right">Actions</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {apiKeys.map((key) => (
                      <TableRow key={key.id}>
                        <TableCell className="font-medium">{key.name}</TableCell>
                        <TableCell>
                          <Badge
                            variant={
                              key.environment === "production"
                                ? "destructive"
                                : key.environment === "staging"
                                  ? "outline"
                                  : "secondary"
                            }
                          >
                            {key.environment}
                          </Badge>
                        </TableCell>
                        <TableCell>{key.created}</TableCell>
                        <TableCell>{key.expires}</TableCell>
                        <TableCell>{key.lastUsed}</TableCell>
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
                              <DropdownMenuItem>View Usage</DropdownMenuItem>
                              <DropdownMenuItem>Rename</DropdownMenuItem>
                              <DropdownMenuSeparator />
                              <DropdownMenuItem className="text-destructive">Revoke Key</DropdownMenuItem>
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

        <TabsContent value="general">
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ delay: 0.2, duration: 0.4 }}
          >
            <Card className="border-destructive/20">
              <CardHeader>
                <CardTitle>General Settings</CardTitle>
                <CardDescription>Manage general settings for your queue system</CardDescription>
              </CardHeader>
              <CardContent>
                <div className="space-y-6">
                  <div className="space-y-2">
                    <h3 className="text-lg font-medium">Project Settings</h3>
                    <p className="text-sm text-muted-foreground">Configure your project settings and preferences</p>
                  </div>
                  <div className="space-y-4">
                    <div className="grid gap-2">
                      <label className="text-sm font-medium leading-none peer-disabled:cursor-not-allowed peer-disabled:opacity-70">
                        Project Name
                      </label>
                      <input
                        className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
                        defaultValue="Production API"
                      />
                    </div>
                    <div className="grid gap-2">
                      <label className="text-sm font-medium leading-none peer-disabled:cursor-not-allowed peer-disabled:opacity-70">
                        Default Queue
                      </label>
                      <select className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50">
                        <option value="default">Default</option>
                        <option value="high-priority">High Priority</option>
                        <option value="low-priority">Low Priority</option>
                      </select>
                    </div>
                  </div>
                  <Button>Save Changes</Button>
                </div>
              </CardContent>
            </Card>
          </motion.div>
        </TabsContent>

        <TabsContent value="notifications">
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ delay: 0.2, duration: 0.4 }}
          >
            <Card className="border-destructive/20">
              <CardHeader>
                <CardTitle>Notification Settings</CardTitle>
                <CardDescription>Configure how you receive notifications about your queue system</CardDescription>
              </CardHeader>
              <CardContent>
                <div className="space-y-6">
                  <div className="space-y-4">
                    <div className="flex items-center space-x-2">
                      <input
                        type="checkbox"
                        id="email-notifications"
                        className="h-4 w-4 rounded border-gray-300 text-destructive focus:ring-destructive"
                        defaultChecked
                      />
                      <label htmlFor="email-notifications" className="text-sm font-medium">
                        Email Notifications
                      </label>
                    </div>
                    <div className="flex items-center space-x-2">
                      <input
                        type="checkbox"
                        id="slack-notifications"
                        className="h-4 w-4 rounded border-gray-300 text-destructive focus:ring-destructive"
                        defaultChecked
                      />
                      <label htmlFor="slack-notifications" className="text-sm font-medium">
                        Slack Notifications
                      </label>
                    </div>
                    <div className="flex items-center space-x-2">
                      <input
                        type="checkbox"
                        id="webhook-notifications"
                        className="h-4 w-4 rounded border-gray-300 text-destructive focus:ring-destructive"
                      />
                      <label htmlFor="webhook-notifications" className="text-sm font-medium">
                        Webhook Notifications
                      </label>
                    </div>
                  </div>
                  <Button>Save Changes</Button>
                </div>
              </CardContent>
            </Card>
          </motion.div>
        </TabsContent>
      </Tabs>
    </motion.div>
  )
}

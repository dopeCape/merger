
"use client"

import { useEffect, useState } from "react"
import { CalendarIcon, Clock, Check, X } from "lucide-react"
import { format, addSeconds } from "date-fns"
import { useMerger } from "@/lib/hooks/useMerger"
import { useEnvironments } from "@/lib/context/environmentContext"
import { useProjects } from "@/lib/context/projectContext"

import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import { Calendar } from "@/components/ui/calendar"
import { Form, FormControl, FormDescription, FormField, FormItem, FormLabel, FormMessage } from "@/components/ui/form"
import { Input } from "@/components/ui/input"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import {
  Sheet,
  SheetClose,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet"
import { Textarea } from "@/components/ui/textarea"
import { toast } from "@/components/ui/use-toast"
import { Skeleton } from "@/components/ui/skeleton"
import { zodResolver } from "@hookform/resolvers/zod"
import { useForm } from "react-hook-form"
import * as z from "zod"

const cronPattern = new RegExp(
  '^(\\*|([0-9]|[1-5][0-9])(\\-([0-9]|[1-5][0-9]))?(\\,([0-9]|[1-5][0-9]))*) ' + // minute
  '(\\*|([0-9]|1[0-9]|2[0-3])(\\-([0-9]|1[0-9]|2[0-3]))?(\\,([0-9]|1[0-9]|2[0-3]))*) ' + // hour
  '(\\*|([1-9]|[12][0-9]|3[01])(\\-([1-9]|[12][0-9]|3[01]))?(\\,([1-9]|[12][0-9]|3[01]))*) ' + // day of month
  '(\\*|([1-9]|1[012])(\\-([1-9]|1[012]))?(\\,([1-9]|1[012]))*) ' + // month
  '(\\*|([0-6])(\\-([0-6]))?(\\,([0-6]))*)$' // day of week
);

const taskFormSchema = z.object({
  name: z.string().min(2, {
    message: "Task name must be at least 2 characters.",
  }),
  queueId: z.string({
    required_error: "Please select a queue.",
  }),
  type: z.enum(["immediate", "scheduled", "delayed", "cron"], {
    required_error: "Please select a task type.",
  }),
  scheduledAt: z.date().optional(),
  delaySeconds: z.coerce.number().min(1).optional(),
  cronExpression: z.string().optional(),
  payload: z.string().optional(),
  url: z.string().url({ message: "Please enter a valid URL" }),
  // The key fix: make headers a non-optional array with a default item
  headers: z.array(z.object({
    key: z.string(),
    value: z.string()
  })).nonempty({ message: "At least one header is required" }).default([{ key: "", value: "" }])
})
  .refine(
    (data) => {
      if (data.type === 'cron') {
        return data.cronExpression && cronPattern.test(data.cronExpression);
      }
      if (data.type === 'scheduled') {
        return !!data.scheduledAt;
      }
      if (data.type === 'delayed') {
        return !!data.delaySeconds;
      }
      return true;
    },
    {
      message: "Required field for the selected task type is missing",
      path: ["type"],
    }
  )
  .refine(
    (data) => {
      if (!data.payload) return true;
      try {
        JSON.parse(data.payload);
        return true;
      } catch (e) {
        return false;
      }
    },
    {
      message: "Invalid JSON in payload",
      path: ["payload"],
    }
  );

// Define the type based on the schema
type TaskFormValues = z.infer<typeof taskFormSchema>;

// Default values matching the schema type - ensure headers matches the schema default
const defaultValues: Partial<TaskFormValues> = {
  payload: '{\n  "key": "value"\n}',
  type: "immediate",
  headers: [{ key: "", value: "" }]
}


export function CreateTaskSheet() {
  const [open, setOpen] = useState(false)
  const [queues, setQueues] = useState<any[]>([])
  const [isLoadingQueues, setIsLoadingQueues] = useState(true)
  const [isJsonValid, setIsJsonValid] = useState(true)
  const { client } = useMerger()
  const { selectedEnvironment } = useEnvironments()
  const { selectedProject } = useProjects()

  const form = useForm<TaskFormValues>({
    resolver: zodResolver(taskFormSchema) as any,
    defaultValues,
  })

  // Watch type to conditionally show fields
  const taskType = form.watch("type")
  const payload = form.watch("payload")
  const headers = form.watch("headers")

  // Validate JSON as user types
  useEffect(() => {
    if (!payload) {
      setIsJsonValid(true);
      return;
    }

    try {
      JSON.parse(payload);
      setIsJsonValid(true);
    } catch (e) {
      setIsJsonValid(false);
    }
  }, [payload]);

  // Load queues from the current environment
  useEffect(() => {
    if (!open || !selectedEnvironment || !selectedProject) return;

    const loadQueues = async () => {
      setIsLoadingQueues(true);
      try {
        const environmentClient = client?.projects(selectedProject.id).environment(selectedEnvironment.id);
        const result = await environmentClient?.listQueues();
        setQueues(result?.items || []);
      } catch (error) {
        console.error("Failed to load queues:", error);
        toast({
          title: "Error",
          description: "Failed to load queues. Please try again.",
          variant: "destructive",
        });
      } finally {
        setIsLoadingQueues(false);
      }
    };

    loadQueues();
  }, [open, selectedEnvironment, selectedProject, client]);

  // Reset fields when task type changes
  useEffect(() => {
    if (taskType === "immediate") {
      form.setValue("scheduledAt", undefined);
      form.setValue("delaySeconds", undefined);
      form.setValue("cronExpression", undefined);
    } else if (taskType === "scheduled") {
      form.setValue("delaySeconds", undefined);
      form.setValue("cronExpression", undefined);
    } else if (taskType === "delayed") {
      form.setValue("scheduledAt", undefined);
      form.setValue("cronExpression", undefined);
    } else if (taskType === "cron") {
      form.setValue("scheduledAt", undefined);
      form.setValue("delaySeconds", undefined);
    }
  }, [taskType, form]);

  const addHeader = () => {
    const currentHeaders = form.getValues("headers");
    form.setValue("headers", [...currentHeaders, { key: "", value: "" }]);
  };

  const removeHeader = (index: number) => {
    const currentHeaders = form.getValues("headers");

    // Prevent removing the last header
    if (currentHeaders.length <= 1) {
      // Just reset it to empty values
      form.setValue("headers", [{ key: "", value: "" }]);
      return;
    }

    const newHeaders = currentHeaders.filter((_, i) => i !== index);

    form.setValue("headers", newHeaders as any);
  };
  const onSubmit = async (data: TaskFormValues) => {
    if (!selectedEnvironment || !selectedProject) {
      toast({
        title: "Error",
        description: "No environment or project selected",
        variant: "destructive",
      });
      return;
    }

    try {
      // Prepare the task data based on type
      const taskData: any = {
        name: data.name,
        url: data.url,
      };

      // Add payload if present
      if (data.payload) {
        taskData.payload = data.payload;
      }

      // Fixed headers handling - headers is now guaranteed to be an array
      if (data.headers.length > 0) {
        const filteredHeaders = data.headers.filter(h => h.key && h.value);
        if (filteredHeaders.length > 0) {
          taskData.headers = filteredHeaders.reduce((acc: Record<string, string>, curr) => {
            acc[curr.key] = curr.value;
            return acc;
          }, {});
        }
      }

      // Add type-specific fields
      if (data.type === "cron" && data.cronExpression) {
        taskData.cron_expression = data.cronExpression;
      } else if (data.type === "scheduled" && data.scheduledAt) {
        taskData.scheduled_at = Math.floor(data.scheduledAt.getTime() / 1000); // Convert to Unix timestamp
      } else if (data.type === "delayed" && data.delaySeconds) {
        taskData.delay_seconds = data.delaySeconds;
      }

      const queueClient = client?.projects(selectedProject.id)
        .environment(selectedEnvironment.id)
        .queue(data.queueId);

      await queueClient?.createTask(taskData);

      toast({
        title: "Task created",
        description: `Created ${data.type} task: ${data.name}`,
      });

      setOpen(false);
      form.reset(defaultValues);
    } catch (error) {
      console.error("Failed to create task:", error);
      toast({
        title: "Error",
        description: "Failed to create task. Please try again.",
        variant: "destructive",
      });
    }
  };

  return (
    <Sheet open={open} onOpenChange={setOpen}>
      <SheetTrigger asChild>
        <Button>Create Task</Button>
      </SheetTrigger>
      <SheetContent className="sm:max-w-[540px] overflow-y-auto max-h-screen">
        <SheetHeader>
          <SheetTitle>Create New Task</SheetTitle>
          <SheetDescription>Add a new task to your queue.</SheetDescription>
        </SheetHeader>
        <Form {...form}>
          <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-6 py-6">
            <FormField
              control={form.control}
              name="name"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Name</FormLabel>
                  <FormControl>
                    <Input placeholder="process-data" {...field} />
                  </FormControl>
                  <FormDescription>A unique name for your task.</FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="queueId"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Queue</FormLabel>
                  {isLoadingQueues ? (
                    <Skeleton className="h-10 w-full" />
                  ) : (
                    <Select onValueChange={field.onChange} defaultValue={field.value}>
                      <FormControl>
                        <SelectTrigger>
                          <SelectValue placeholder="Select a queue" />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        {queues.length === 0 ? (
                          <SelectItem value="no-queues" disabled>
                            No queues available
                          </SelectItem>
                        ) : (
                          queues.map((queue) => (
                            <SelectItem key={queue.id} value={queue.id}>
                              {queue.name}
                            </SelectItem>
                          ))
                        )}
                      </SelectContent>
                    </Select>
                  )}
                  <FormDescription>The queue this task belongs to.</FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="type"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Task Type</FormLabel>
                  <Select onValueChange={field.onChange} defaultValue={field.value}>
                    <FormControl>
                      <SelectTrigger>
                        <SelectValue placeholder="Select a type" />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      <SelectItem value="immediate">Immediate</SelectItem>
                      <SelectItem value="scheduled">Scheduled</SelectItem>
                      <SelectItem value="delayed">Delayed</SelectItem>
                      <SelectItem value="cron">Cron Job</SelectItem>
                    </SelectContent>
                  </Select>
                  <FormDescription>When this task should run.</FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            {taskType === "cron" && (
              <FormField
                control={form.control}
                name="cronExpression"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Cron Expression</FormLabel>
                    <FormControl>
                      <Input placeholder="0 * * * *" {...field} value={field.value || ""} />
                    </FormControl>
                    <FormDescription>
                      Standard cron expression (e.g., "0 * * * *" for hourly).
                    </FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />
            )}

            {taskType === "scheduled" && (
              <FormField
                control={form.control}
                name="scheduledAt"
                render={({ field }) => (
                  <FormItem className="flex flex-col">
                    <FormLabel>Schedule Date & Time</FormLabel>
                    <Popover>
                      <PopoverTrigger asChild>
                        <FormControl>
                          <Button
                            variant={"outline"}
                            className={cn("w-full pl-3 text-left font-normal", !field.value && "text-muted-foreground")}
                          >
                            {field.value ? format(field.value, "PPP HH:mm:ss") : <span>Pick a date and time</span>}
                            <CalendarIcon className="ml-auto h-4 w-4 opacity-50" />
                          </Button>
                        </FormControl>
                      </PopoverTrigger>
                      <PopoverContent className="w-auto p-0" align="start">
                        <Calendar
                          mode="single"
                          selected={field.value}
                          onSelect={(date) => {
                            // Preserve time if already set, otherwise use current time
                            if (date) {
                              const newDate = new Date(date);
                              if (field.value) {
                                newDate.setHours(field.value.getHours());
                                newDate.setMinutes(field.value.getMinutes());
                                newDate.setSeconds(field.value.getSeconds());
                              } else {
                                const now = new Date();
                                newDate.setHours(now.getHours());
                                newDate.setMinutes(now.getMinutes());
                                newDate.setSeconds(now.getSeconds());
                              }
                              field.onChange(newDate);
                            }
                          }}
                          autoFocus

                        />
                        <div className="border-t p-3">
                          <div className="flex items-center gap-2">
                            <Input
                              type="time"
                              step="1"
                              value={field.value ? format(field.value, "HH:mm:ss") : ""}
                              onChange={(e) => {
                                if (!e.target.value || !field.value) return;
                                const [hours, minutes, seconds] = e.target.value.split(':').map(Number);
                                const newDate = new Date(field.value);
                                newDate.setHours(hours || 0);
                                newDate.setMinutes(minutes || 0);
                                newDate.setSeconds(seconds || 0);
                                field.onChange(newDate);
                              }}
                            />
                            <Clock className="h-4 w-4" />
                          </div>
                        </div>
                      </PopoverContent>
                    </Popover>
                    <FormDescription>The exact date and time when this task should run.</FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />
            )}

            {taskType === "delayed" && (
              <FormField
                control={form.control}
                name="delaySeconds"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Delay (seconds)</FormLabel>
                    <FormControl>
                      <Input
                        type="number"
                        min="1"
                        placeholder="60"
                        {...field}
                        onChange={e => field.onChange(parseInt(e.target.value) || undefined)}
                        value={field.value?.toString() || ""}
                      />
                    </FormControl>
                    <FormDescription>
                      Run this task after this many seconds from now.
                      {field.value ? (
                        <span className="block text-sm text-muted-foreground">
                          (Will run at: {format(addSeconds(new Date(), field.value), "PPP HH:mm:ss")})
                        </span>
                      ) : null}
                    </FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />
            )}

            <FormField
              control={form.control}
              name="url"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Destination URL</FormLabel>
                  <FormControl>
                    <Input placeholder="https://example.com/api/webhook" {...field} />
                  </FormControl>
                  <FormDescription>The URL that will be called when this task executes.</FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            <div>
              <div className="flex items-center justify-between mb-2">
                <FormLabel>HTTP Headers</FormLabel>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={addHeader}
                >
                  Add Header
                </Button>
              </div>

              {headers.map((_, index) => (
                <div key={index} className="flex gap-2 mb-2">
                  <FormField
                    control={form.control}
                    name={`headers.${index}.key`}
                    render={({ field }) => (
                      <FormItem className="flex-1">
                        <FormControl>
                          <Input placeholder="Header name" {...field} />
                        </FormControl>
                      </FormItem>
                    )}
                  />
                  <FormField
                    control={form.control}
                    name={`headers.${index}.value`}
                    render={({ field }) => (
                      <FormItem className="flex-1">
                        <FormControl>
                          <Input placeholder="Header value" {...field} />
                        </FormControl>
                      </FormItem>
                    )}
                  />
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    onClick={() => removeHeader(index)}
                    disabled={headers.length === 1 && index === 0}
                  >
                    <X className="h-4 w-4" />
                  </Button>
                </div>
              ))}
              <FormDescription>HTTP headers to send with the request.</FormDescription>
            </div>

            <FormField
              control={form.control}
              name="payload"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Payload (JSON)</FormLabel>
                  <div className="relative">
                    <FormControl>
                      <Textarea
                        placeholder='{ "key": "value" }'
                        className={cn(
                          "font-mono h-32 resize-none",
                          !isJsonValid && "border-red-500 focus-visible:ring-red-500"
                        )}
                        {...field}
                      />
                    </FormControl>
                    <div className="absolute right-2 top-2">
                      {field.value && (
                        isJsonValid
                          ? <Check className="h-5 w-5 text-green-500" />
                          : <X className="h-5 w-5 text-red-500" />
                      )}
                    </div>
                  </div>
                  <FormDescription>
                    The JSON payload to be sent to the destination URL.
                    {!isJsonValid && field.value && (
                      <span className="text-red-500 block mt-1">Invalid JSON format</span>
                    )}
                  </FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            <SheetFooter>
              <SheetClose asChild>
                <Button variant="outline" type="button">Cancel</Button>
              </SheetClose>
              <Button type="submit">Create Task</Button>
            </SheetFooter>
          </form>
        </Form>
      </SheetContent>
    </Sheet>
  )
}

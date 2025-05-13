"use client"

import { useState } from "react"
import { Copy, Key } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Form, FormControl, FormDescription, FormField, FormItem, FormLabel, FormMessage } from "@/components/ui/form"
import { Input } from "@/components/ui/input"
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
import { toast } from "@/components/ui/use-toast"
import { zodResolver } from "@hookform/resolvers/zod"
import { useForm } from "react-hook-form"
import * as z from "zod"

const apiKeyFormSchema = z.object({
  name: z.string().min(2, {
    message: "API key name must be at least 2 characters.",
  }),
  environment: z.string({
    required_error: "Please select an environment.",
  }),
  expiration: z.string({
    required_error: "Please select an expiration period.",
  }),
})

type ApiKeyFormValues = z.infer<typeof apiKeyFormSchema>

const defaultValues: Partial<ApiKeyFormValues> = {
  expiration: "30days",
}

export function CreateApiKeySheet() {
  const [open, setOpen] = useState(false)
  const [apiKey, setApiKey] = useState<string | null>(null)

  const form = useForm<ApiKeyFormValues>({
    resolver: zodResolver(apiKeyFormSchema),
    defaultValues,
  })

  function onSubmit(data: ApiKeyFormValues) {
    // Generate a fake API key
    const generatedKey = `qm_${Math.random().toString(36).substring(2, 15)}${Math.random().toString(36).substring(2, 15)}`
    setApiKey(generatedKey)

    toast({
      title: "API key created",
      description: `Created API key: ${data.name}`,
    })
  }

  function copyToClipboard() {
    if (apiKey) {
      navigator.clipboard.writeText(apiKey)
      toast({
        title: "Copied to clipboard",
        description: "API key has been copied to clipboard",
      })
    }
  }

  function closeSheet() {
    setOpen(false)
    setApiKey(null)
    form.reset(defaultValues)
  }

  return (
    <Sheet open={open} onOpenChange={setOpen}>
      <SheetTrigger asChild>
        <Button>Create API Key</Button>
      </SheetTrigger>
      <SheetContent className="sm:max-w-[540px]">
        <SheetHeader>
          <SheetTitle>Create New API Key</SheetTitle>
          <SheetDescription>Generate a new API key for your application.</SheetDescription>
        </SheetHeader>

        {!apiKey ? (
          <Form {...form}>
            <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-6 py-6">
              <FormField
                control={form.control}
                name="name"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Name</FormLabel>
                    <FormControl>
                      <Input placeholder="Production API Key" {...field} />
                    </FormControl>
                    <FormDescription>A descriptive name for your API key.</FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <div className="grid grid-cols-2 gap-4">
                <FormField
                  control={form.control}
                  name="environment"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>Environment</FormLabel>
                      <Select onValueChange={field.onChange} defaultValue={field.value}>
                        <FormControl>
                          <SelectTrigger>
                            <SelectValue placeholder="Select environment" />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent>
                          <SelectItem value="development">Development</SelectItem>
                          <SelectItem value="staging">Staging</SelectItem>
                          <SelectItem value="production">Production</SelectItem>
                        </SelectContent>
                      </Select>
                      <FormDescription>The environment this key is for.</FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name="expiration"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>Expiration</FormLabel>
                      <Select onValueChange={field.onChange} defaultValue={field.value}>
                        <FormControl>
                          <SelectTrigger>
                            <SelectValue placeholder="Select expiration" />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent>
                          <SelectItem value="7days">7 days</SelectItem>
                          <SelectItem value="30days">30 days</SelectItem>
                          <SelectItem value="90days">90 days</SelectItem>
                          <SelectItem value="1year">1 year</SelectItem>
                          <SelectItem value="never">Never</SelectItem>
                        </SelectContent>
                      </Select>
                      <FormDescription>When this key should expire.</FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>
              <SheetFooter>
                <SheetClose asChild>
                  <Button variant="outline" onClick={closeSheet}>
                    Cancel
                  </Button>
                </SheetClose>
                <Button type="submit">Generate Key</Button>
              </SheetFooter>
            </form>
          </Form>
        ) : (
          <div className="py-6 space-y-6">
            <div className="rounded-md bg-muted p-4">
              <div className="flex items-center space-x-2 mb-2">
                <Key className="h-4 w-4 text-destructive" />
                <h4 className="font-medium">Your API Key</h4>
              </div>
              <p className="text-sm text-muted-foreground mb-2">
                This is the only time you'll see this key. Make sure to copy it now.
              </p>
              <div className="flex items-center space-x-2">
                <code className="relative rounded bg-muted px-[0.3rem] py-[0.2rem] font-mono text-sm font-semibold text-foreground flex-1 overflow-x-auto">
                  {apiKey}
                </code>
                <Button variant="outline" size="sm" onClick={copyToClipboard}>
                  <Copy className="h-4 w-4" />
                </Button>
              </div>
            </div>
            <SheetFooter>
              <Button onClick={closeSheet}>Done</Button>
            </SheetFooter>
          </div>
        )}
      </SheetContent>
    </Sheet>
  )
}

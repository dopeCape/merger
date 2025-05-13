"use client"

import * as React from "react"
import { Check, ChevronsUpDown, Settings, Loader2 } from "lucide-react"
import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from "@/components/ui/command"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover"
import { useRouter, useParams } from "next/navigation"
import { useEnvironments } from "@/lib/context/environmentContext"
import { useProjects } from "@/lib/context/projectContext"

type PopoverTriggerProps = React.ComponentPropsWithoutRef<typeof PopoverTrigger>
interface EnvironmentSwitcherProps extends PopoverTriggerProps {
  path: string
}
export function EnvironmentSwitcher({ className, path }: EnvironmentSwitcherProps) {
  const [open, setOpen] = React.useState(false)

  const {
    environments,
    isLoading,
    selectedEnvironment,
    navigateToEnvironment
  } = useEnvironments()

  const { selectedProject } = useProjects()
  const router = useRouter()
  const params = useParams()
  const { pid, eid } = params as { pid: string; eid: string }

  const currentEnvironment = selectedEnvironment ||
    (eid && environments.length ? environments.find(e => e.id === eid) : null)

  const handleSelectEnvironment = (environmentId: string) => {
    if (environmentId === eid) {
      setOpen(false)
      return
    }
    let pathToNavigate = environmentId
    if (path) {
      pathToNavigate = `${environmentId}/${path}`
    }
    navigateToEnvironment(pid, pathToNavigate)
    setOpen(false)
  }

  const handleOpenSettings = () => {
    router.push(`/project/${pid}/${eid}/settings/environments`)
    setOpen(false)
  }

  if (isLoading) {
    return (
      <Button variant="outline" className={cn("w-full justify-start", className)} disabled>
        <Loader2 className="mr-2 h-4 w-4 animate-spin" />
      </Button>
    )
  }

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button
          variant="outline"
          role="combobox"
          aria-expanded={open}
          aria-label="Select environment"
          className={cn("w-full justify-between", className)}
        >
          {currentEnvironment?.name || "Select Environment"}
          <ChevronsUpDown className="ml-auto h-4 w-4 shrink-0 opacity-50" />
        </Button>
      </PopoverTrigger>
      <PopoverContent className="w-[200px] p-0">
        <Command>
          <CommandList>
            <CommandInput placeholder="Search environment..." />
            <CommandEmpty>No environment found.</CommandEmpty>
            {environments.length > 0 && (
              <CommandGroup heading={`${selectedProject?.name || 'Project'} Environments`}>
                {environments.map((environment) => (
                  <CommandItem
                    key={environment.id}
                    onSelect={() => handleSelectEnvironment(environment.id)}
                    className="text-sm"
                  >
                    {environment.name}
                    {environment.isDefault && (
                      <span className="ml-2 text-xs text-muted-foreground">(Default)</span>
                    )}
                    <Check
                      className={cn(
                        "ml-auto h-4 w-4",
                        environment.id === currentEnvironment?.id ? "opacity-100" : "opacity-0"
                      )}
                    />
                  </CommandItem>
                ))}
              </CommandGroup>
            )}
          </CommandList>
          {selectedProject && (
            <div className="border-t border-border p-2">
              <Button
                variant="ghost"
                size="sm"
                className="w-full justify-start text-sm"
                onClick={handleOpenSettings}
              >
                <Settings className="mr-2 h-4 w-4" />
                Manage Environments
              </Button>
            </div>
          )}
        </Command>
      </PopoverContent>
    </Popover>
  )
}

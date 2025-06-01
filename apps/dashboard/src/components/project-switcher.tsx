"use client"

import * as React from "react"
import { Check, ChevronsUpDown, PlusCircle, Loader2 } from "lucide-react"
import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
  CommandSeparator,
} from "@/components/ui/command"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover"
import { useRouter } from "next/navigation"
import { useProjects } from "@/lib/context/projectContext"
import { useEnvironments } from "@/lib/context/environmentContext"
import { useParams } from "next/navigation"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { useMerger } from "@/lib/hooks/useMerger"

type PopoverTriggerProps = React.ComponentPropsWithoutRef<typeof PopoverTrigger>
interface ProjectSwitcherProps extends PopoverTriggerProps { }

export function ProjectSwitcher({ className }: ProjectSwitcherProps) {
  const [open, setOpen] = React.useState(false)
  const [createDialogOpen, setCreateDialogOpen] = React.useState(false)
  const [newProjectName, setNewProjectName] = React.useState("")

  const {
    projects,
    isLoading,
    createProject,
    isCreating,
    selectedProject
  } = useProjects()

  const { getDefaultEnvironment } = useEnvironments()
  const router = useRouter()
  const { client } = useMerger()
  const params = useParams()
  const { pid } = params as { pid?: string }

  const currentProject = selectedProject || (pid ? projects.find(p => p.id === pid) : null)

  const handleCreateProject = async () => {
    if (!newProjectName.trim()) return

    try {
      const newProject = await createProject({ name: newProjectName })
      setNewProjectName("")
      setCreateDialogOpen(false)
      const environment = getDefaultEnvironment()
      if (environment) {
        router.push(`/project/${newProject.id}/${environment.id}`)
      }
    } catch (error) {
      console.error("Failed to create project:", error)
    }
  }

  const handleSelectProject = async (projectId: string) => {
    if (projectId === pid) {
      setOpen(false)
      return
    }
    try {
      const projectEnvironments = await client?.projects(projectId).listEnvironments()
      if (projectEnvironments && projectEnvironments.items.length > 0) {
        const defaultEnv = projectEnvironments.items[0]
        console.log("default env ", defaultEnv)
        router.push(`/project/${projectId}/${defaultEnv.id}`)
      } else {
      }
    } catch (error) {
      console.error("Failed to navigate to project:", error)
      // router.push(`/project/${projectId}`)
    }

    setOpen(false)
  }

  if (isLoading) {
    return (
      <Button variant="outline" className={cn("w-[200px] justify-start", className)} disabled>
        <Loader2 className="mr-2 h-4 w-4 animate-spin" />
      </Button>
    )
  }

  return (
    <>
      <Popover open={open} onOpenChange={setOpen}>
        <PopoverTrigger asChild>
          <Button
            variant="outline"
            role="combobox"
            aria-expanded={open}
            aria-label="Select a project"
            className={cn("w-[200px] justify-between", className)}
          >
            {currentProject?.name || "Select Project"}
            <ChevronsUpDown className="ml-auto h-4 w-4 shrink-0 opacity-50" />
          </Button>
        </PopoverTrigger>
        <PopoverContent className="w-[200px] p-0">
          <Command>
            <CommandList>
              <CommandInput placeholder="Search project..." />
              <CommandEmpty>No project found.</CommandEmpty>
              {projects.length > 0 && (
                <CommandGroup heading="Projects">
                  {projects.map((project) => (
                    <CommandItem
                      key={project.id}
                      onSelect={() => handleSelectProject(project.id)}
                      className="text-sm"
                    >
                      {project.name}
                      <Check
                        className={cn(
                          "ml-auto h-4 w-4",
                          project.id === currentProject?.id ? "opacity-100" : "opacity-0"
                        )}
                      />
                    </CommandItem>
                  ))}
                </CommandGroup>
              )}
            </CommandList>
            <CommandSeparator />
            <CommandList>
              <CommandGroup>
                <CommandItem
                  onSelect={() => {
                    setOpen(false)
                    setCreateDialogOpen(true)
                  }}
                >
                  <PlusCircle className="mr-2 h-4 w-4" />
                  Create Project
                </CommandItem>
              </CommandGroup>
            </CommandList>
          </Command>
        </PopoverContent>
      </Popover>

      <Dialog open={createDialogOpen} onOpenChange={setCreateDialogOpen}>
        <DialogContent className="sm:max-w-[425px]">
          <DialogHeader>
            <DialogTitle>Create Project</DialogTitle>
            <DialogDescription>
              Create a new project to organize your queues and tasks.
            </DialogDescription>
          </DialogHeader>
          <div className="grid gap-4 py-4">
            <div className="grid grid-cols-4 items-center gap-4">
              <Label htmlFor="name" className="text-right">
                Name
              </Label>
              <Input
                id="name"
                value={newProjectName}
                onChange={(e) => setNewProjectName(e.target.value)}
                className="col-span-3"
                placeholder="My Awesome Project"
              />
            </div>
          </div>
          <DialogFooter>
            <Button
              type="submit"
              onClick={handleCreateProject}
              disabled={isCreating || !newProjectName.trim()}
            >
              {isCreating ? (
                <>
                  <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                  Creating...
                </>
              ) : (
                "Create"
              )}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  )
}

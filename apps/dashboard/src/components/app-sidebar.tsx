"use client"

import Link from "next/link"
import { usePathname, useParams } from "next/navigation"
import { Settings, Layers, Database, Clock, PlayCircle, Home } from "lucide-react"
import { ProjectSwitcher } from "@/components/project-switcher"
import { useProjects } from "@/lib/context/projectContext"
import { useEnvironments } from "@/lib/context/environmentContext"

export function SimpleSidebar() {
  const pathname = usePathname()
  const params = useParams()
  const { pid, eid } = params as { pid: string; eid: string }

  const { getProjectById } = useProjects()
  const { getEnvironmentById } = useEnvironments()

  const currentProject = getProjectById(pid)
  const currentEnvironment = getEnvironmentById(eid)

  const basePath = `/project/${pid}/${eid}`

  const isPathActive = (path: string) => {
    const fullPath = `${basePath}${path}`
    if (path === '') {
      return pathname === basePath
    }
    return pathname.startsWith(fullPath)
  }

  return (
    <div className="h-screen w-64 flex-shrink-0 bg-[#111] border-r border-border flex flex-col overflow-hidden">
      <div className="border-b border-border">
        <div className="flex items-center px-4 py-2">
          <ProjectSwitcher />
        </div>
      </div>
      <div className="flex-1 overflow-y-auto py-2">
        <ul className="space-y-1 px-2">
          <NavItem
            href={`${basePath}`}
            icon={<Home className="h-4 w-4" />}
            label="Dashboard"
            isActive={isPathActive('')}
          />
          <NavItem
            href={`${basePath}/environments`}
            icon={<Layers className="h-4 w-4" />}
            label="Environments"
            isActive={isPathActive('/environments')}
          />
          <NavItem
            href={`${basePath}/queues`}
            icon={<Database className="h-4 w-4" />}
            label="Queues"
            isActive={isPathActive('/queues')}
          />
          <NavItem
            href={`${basePath}/tasks`}
            icon={<Clock className="h-4 w-4" />}
            label="Tasks & Crons"
            isActive={isPathActive('/tasks')}
          />
          <NavItem
            href={`/settings`}
            icon={<Settings className="h-4 w-4" />}
            label="Settings"
            isActive={isPathActive('/settings')}
          />
        </ul>
      </div>
      <div className="border-t border-border p-4">
        <div className="flex flex-col space-y-2">
          <div className="text-xs text-muted-foreground">
            Current Project: <span className="font-medium text-foreground">{currentProject?.name || ''}</span>
          </div>
          <div className="text-xs text-muted-foreground">
            Environment: <span className="font-medium text-foreground">{currentEnvironment?.name || ''}</span>
          </div>
        </div>
      </div>
    </div>
  )
}

function NavItem({ href, icon, label, isActive }: {
  href: string;
  icon: React.ReactNode;
  label: string;
  isActive: boolean;
}) {
  return (
    <li>
      <Link
        href={href}
        className={`flex items-center rounded-md px-3 py-2 text-sm transition-colors ${isActive
          ? 'bg-primary/10 text-primary font-medium'
          : 'text-muted-foreground hover:bg-primary/5 hover:text-foreground'
          }`}
      >
        <span className="mr-3">{icon}</span>
        {label}
      </Link>
    </li>
  )
}

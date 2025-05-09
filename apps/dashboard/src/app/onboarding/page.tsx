"use client";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useProjects } from "@/lib/context/projectContext";
import { LoaderCircle } from "lucide-react";
import * as motion from "motion/react-client";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";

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

const projectSchema = z.object({
  name: z.string()
    .min(3, "Project name must be at least 3 characters")
    .max(15, "Project name must be at most 15 characters")
});

type ProjectFormData = z.infer<typeof projectSchema>;

export default function Page() {
  const { createProject, isCreating } = useProjects();
  const [formSuccess, setFormSuccess] = useState(false);
  const [apiError, setApiError] = useState<string | null>(null);
  const {
    register,
    handleSubmit,
    reset,
    formState: { errors }
  } = useForm<ProjectFormData>({
    resolver: zodResolver(projectSchema),
    defaultValues: {
      name: ""
    }
  });

  const onSubmit = async (data: ProjectFormData) => {
    setApiError(null);

    try {
      await createProject(data);
      setFormSuccess(true);
      reset();

      // Reset success message after 3 seconds
      setTimeout(() => {
        setFormSuccess(false);
      }, 3000);
    } catch (error) {
      console.error("Project creation error:", error);
      setApiError(error instanceof Error ? error.message : "Failed to create project");
    }
  };
  return (
    <div className="w-screen h-screen grid place-items-center ">
      <motion.div
        className="flex flex-col items-center max-w-md w-full p-6 "
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5 }}
      >
        <h1 className="text-4xl font-bold">
          Welcome to Merger
        </h1>
        <h3 className="italic mt-2 text-center">
          Start by creating your first project.
        </h3>

        {formSuccess && (
          <motion.div
            className="mt-4 p-3 bg-green-100 text-green-700 rounded-md w-full text-center"
            initial={{ opacity: 0, height: 0 }}
            animate={{ opacity: 1, height: "auto" }}
          >
            Project created successfully! Default environments (development and production) have been created.
          </motion.div>
        )}

        {apiError && (
          <motion.div
            className="mt-4 p-3 bg-red-100 text-red-700 rounded-md w-full text-center"
            initial={{ opacity: 0, height: 0 }}
            animate={{ opacity: 1, height: "auto" }}
          >
            {apiError}
          </motion.div>
        )}

        <form onSubmit={handleSubmit(onSubmit)} className="w-full mt-8">
          <motion.div
            className="grid gap-3 mb-6"
            {...animationProps}
          >
            <Label htmlFor="projectName">Project Name</Label>
            <Input
              id="projectName"
              type="text"
              placeholder="My Awesome Project"
              {...register("name")}
              aria-invalid={errors.name ? "true" : "false"}
            />
            {errors.name && (
              <p className="text-red-500 text-sm mt-1">{errors.name.message}</p>
            )}
          </motion.div>

          <motion.div className="text-sm text-gray-500 mb-6" {...animationProps}>
            <p>Note: Creating a project will automatically set up two default environments:</p>
            <ul className="list-disc pl-5 mt-2">
              <li>Development</li>
              <li>Production</li>
            </ul>
          </motion.div>

          <motion.div
            {...animationProps}
            className="cursor-pointer"
          >
            <Button
              type="submit"
              className="w-full cursor-pointer"
              disabled={isCreating}
            >
              {isCreating ? <LoaderCircle className="animate-spin mr-2" /> : "Create Project"}
            </Button>
          </motion.div>
        </form>
      </motion.div>
    </div>
  );
}

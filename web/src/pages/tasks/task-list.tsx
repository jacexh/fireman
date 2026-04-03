import { useState } from "react";
import { useNavigate } from "react-router";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Play, Pause, Square, RotateCw, Trash2 } from "lucide-react";
import { useTasks, useDeleteTask, useStartTask, usePauseTask, useResumeTask, useStopTask } from "@/hooks/use-tasks";
import { TaskCreateDialog } from "./task-create-dialog";
import { TaskStatus } from "@/types/api";
import { TASK_STATUS_LABELS, TASK_STATUS_COLORS } from "@/lib/constants";
import { cn, formatTimestamp } from "@/lib/utils";

export default function TaskListPage() {
  const navigate = useNavigate();
  const [cursor, setCursor] = useState<string | undefined>();
  const { data, isLoading } = useTasks({ cursor, limit: 20 });
  const deleteTask = useDeleteTask();
  const startTask = useStartTask();
  const pauseTask = usePauseTask();
  const resumeTask = useResumeTask();
  const stopTask = useStopTask();

  return (
    <div className="p-6 space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-2xl font-semibold">Tasks</h1>
        <TaskCreateDialog />
      </div>
      {isLoading ? (
        <p className="text-muted-foreground">Loading...</p>
      ) : (
        <>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Name</TableHead>
                <TableHead>Status</TableHead>
                <TableHead>Created</TableHead>
                <TableHead>Actions</TableHead>
                <TableHead className="w-16" />
              </TableRow>
            </TableHeader>
            <TableBody>
              {data?.data.map((task) => (
                <TableRow key={task.id}>
                  <TableCell>
                    <button
                      type="button"
                      className="font-medium text-left hover:underline cursor-pointer"
                      onClick={() => navigate(`/tasks/${task.id}`)}
                    >
                      {task.name}
                    </button>
                  </TableCell>
                  <TableCell>
                    <Badge className={cn("text-xs", TASK_STATUS_COLORS[task.status])}>
                      {TASK_STATUS_LABELS[task.status]}
                    </Badge>
                  </TableCell>
                  <TableCell className="text-muted-foreground">{formatTimestamp(task.createdAt)}</TableCell>
                  <TableCell>
                    <div className="flex gap-1">
                      {task.status === TaskStatus.Pending && (
                        <Button variant="ghost" size="icon" title="Start" onClick={() => startTask.mutate(task.id)}>
                          <Play className="h-4 w-4" />
                        </Button>
                      )}
                      {task.status === TaskStatus.Running && (
                        <>
                          <Button variant="ghost" size="icon" title="Pause" onClick={() => pauseTask.mutate(task.id)}>
                            <Pause className="h-4 w-4" />
                          </Button>
                          <Button variant="ghost" size="icon" title="Stop" onClick={() => stopTask.mutate(task.id)}>
                            <Square className="h-4 w-4" />
                          </Button>
                        </>
                      )}
                      {task.status === TaskStatus.Paused && (
                        <Button variant="ghost" size="icon" title="Resume" onClick={() => resumeTask.mutate(task.id)}>
                          <RotateCw className="h-4 w-4" />
                        </Button>
                      )}
                    </div>
                  </TableCell>
                  <TableCell>
                    <Button variant="ghost" size="icon" onClick={() => deleteTask.mutate(task.id)}>
                      <Trash2 className="h-4 w-4" />
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
          {data?.pagination?.hasMore && (
            <div className="flex justify-center">
              <Button variant="outline" onClick={() => setCursor(data.pagination?.cursor)}>Load More</Button>
            </div>
          )}
        </>
      )}
    </div>
  );
}

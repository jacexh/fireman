import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Plus, Trash2 } from "lucide-react";
import { useEnvVars, useCreateEnvVar, useDeleteEnvVar } from "@/hooks/use-env-vars";
import { ApiClientError } from "@/lib/api-client";
import { formatTimestamp } from "@/lib/utils";

export default function EnvVarsPage() {
  const { data: envVars, isLoading } = useEnvVars();
  const createEnvVar = useCreateEnvVar();
  const deleteEnvVar = useDeleteEnvVar();

  const [showForm, setShowForm] = useState(false);
  const [key, setKey] = useState("");
  const [value, setValue] = useState("");
  const [scope, setScope] = useState("0");

  const handleCreate = () => {
    createEnvVar.mutate({ key, value, scope: Number(scope) }, {
      onSuccess: () => { setKey(""); setValue(""); setScope("0"); setShowForm(false); },
    });
  };

  return (
    <div className="p-6 space-y-6 max-w-4xl">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-semibold">Settings</h1>
          <p className="text-muted-foreground mt-1">Manage environment variables injected into task sandboxes</p>
        </div>
        <Button onClick={() => setShowForm(!showForm)}>
          <Plus className="mr-2 h-4 w-4" /> Add Variable
        </Button>
      </div>

      {showForm && (
        <Card>
          <CardHeader><CardTitle>New Environment Variable</CardTitle></CardHeader>
          <CardContent className="space-y-4">
            <div className="grid grid-cols-2 gap-4">
              <div className="space-y-2">
                <Label htmlFor="key">Key</Label>
                <Input id="key" placeholder="e.g. ANTHROPIC_API_KEY" value={key} onChange={(e) => setKey(e.target.value)} />
              </div>
              <div className="space-y-2">
                <Label htmlFor="value">Value</Label>
                <Input id="value" type="password" placeholder="Value" value={value} onChange={(e) => setValue(e.target.value)} />
              </div>
            </div>
            <div className="space-y-2">
              <Label>Scope</Label>
              <Select value={scope} onValueChange={(v) => v != null && setScope(v)}>
                <SelectTrigger className="w-48"><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="0">Global</SelectItem>
                  <SelectItem value="1">Per-Task</SelectItem>
                </SelectContent>
              </Select>
            </div>
            {createEnvVar.error && (
              <p className="text-sm text-destructive">
                {createEnvVar.error instanceof ApiClientError ? createEnvVar.error.apiError.message : "Failed to create"}
              </p>
            )}
            <div className="flex gap-2">
              <Button onClick={handleCreate} disabled={createEnvVar.isPending || !key.trim() || !value.trim()}>
                {createEnvVar.isPending ? "Creating..." : "Create"}
              </Button>
              <Button variant="outline" onClick={() => setShowForm(false)}>Cancel</Button>
            </div>
          </CardContent>
        </Card>
      )}

      {isLoading ? (
        <p className="text-muted-foreground">Loading...</p>
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Key</TableHead>
              <TableHead>Value</TableHead>
              <TableHead>Scope</TableHead>
              <TableHead>Created</TableHead>
              <TableHead className="w-16" />
            </TableRow>
          </TableHeader>
          <TableBody>
            {envVars?.map((ev) => (
              <TableRow key={ev.id}>
                <TableCell className="font-mono font-medium">{ev.key}</TableCell>
                <TableCell className="font-mono text-muted-foreground">{ev.maskedValue}</TableCell>
                <TableCell>{ev.scope === 0 ? "Global" : "Per-Task"}</TableCell>
                <TableCell className="text-muted-foreground">{formatTimestamp(ev.createdAt)}</TableCell>
                <TableCell>
                  <Button variant="ghost" size="icon" onClick={() => deleteEnvVar.mutate(ev.id)}>
                    <Trash2 className="h-4 w-4" />
                  </Button>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </div>
  );
}

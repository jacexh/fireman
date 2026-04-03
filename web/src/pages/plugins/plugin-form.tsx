import { useState, useEffect } from "react";
import { useNavigate, useParams } from "react-router";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Textarea } from "@/components/ui/textarea";
import {
  Select, SelectContent, SelectItem, SelectTrigger, SelectValue,
} from "@/components/ui/select";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { usePlugin, useCreatePlugin, useUpdatePlugin } from "@/hooks/use-plugins";
import { PluginType } from "@/types/api";
import { PLUGIN_TYPE_LABELS } from "@/lib/constants";
import { ApiClientError } from "@/lib/api-client";

export default function PluginFormPage() {
  const { id } = useParams<{ id: string }>();
  const isEdit = id !== undefined && id !== "new";
  const navigate = useNavigate();

  const { data: existing } = usePlugin(isEdit ? id! : "");
  const createPlugin = useCreatePlugin();
  const updatePlugin = useUpdatePlugin(id ?? "");

  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [type, setType] = useState<PluginType>(PluginType.Skill);

  useEffect(() => {
    if (existing) {
      setName(existing.name);
      setDescription(existing.description);
      setType(existing.type);
    }
  }, [existing]);

  const mutation = isEdit ? updatePlugin : createPlugin;
  const error = mutation.error;

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (isEdit) {
      updatePlugin.mutate({ name, description }, { onSuccess: () => navigate(`/plugins/${id}`) });
    } else {
      createPlugin.mutate({ name, description, type }, { onSuccess: (plugin) => navigate(`/plugins/${plugin.id}`) });
    }
  };

  return (
    <div className="p-6 max-w-2xl">
      <Card>
        <CardHeader>
          <CardTitle>{isEdit ? "Edit Plugin" : "New Plugin"}</CardTitle>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit} className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="name">Name</Label>
              <Input id="name" value={name} onChange={(e) => setName(e.target.value)} required />
            </div>
            <div className="space-y-2">
              <Label htmlFor="description">Description</Label>
              <Textarea id="description" value={description} onChange={(e) => setDescription(e.target.value)} rows={3} />
            </div>
            {!isEdit && (
              <div className="space-y-2">
                <Label>Type</Label>
                <Select value={String(type)} onValueChange={(v) => setType(Number(v) as PluginType)}>
                  <SelectTrigger><SelectValue /></SelectTrigger>
                  <SelectContent>
                    {Object.entries(PLUGIN_TYPE_LABELS).map(([val, label]) => (
                      <SelectItem key={val} value={val}>{label}</SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            )}
            {error && (
              <p className="text-sm text-destructive">
                {error instanceof ApiClientError ? error.apiError.message : "Operation failed"}
              </p>
            )}
            <div className="flex gap-2">
              <Button type="submit" disabled={mutation.isPending}>
                {mutation.isPending ? "Saving..." : "Save"}
              </Button>
              <Button type="button" variant="outline" onClick={() => navigate(-1)}>Cancel</Button>
            </div>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}

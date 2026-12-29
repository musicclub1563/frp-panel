import { useState } from "react"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { useTranslation } from "react-i18next"
import { ConfigurationLayout } from "@/components/base/configuration-layout"
import { DataTable, type DataTableColumn } from "@/components/base/data-table"
import { ListEmpty } from "@/components/base/list-empty"
import { RequestError } from "@/components/base/request-error"
import { StatusBadge } from "@/components/base/status-badge"
import { Button } from "@/components/ui/button"
import { FieldDescription } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { adminCreateUser, adminListUsers, type AdminUser } from "@/lib/api/user"
import { notifySuccess } from "@/lib/notify"

// UserManagementSettings 管理员查看用户列表并创建普通用户。
export function UserManagementSettings() {
  const { t } = useTranslation()
  const client = useQueryClient()
  const users = useQuery({
    queryKey: ["admin", "users"],
    queryFn: () => adminListUsers(),
  })
  const [username, setUsername] = useState("")
  const [email, setEmail] = useState("")
  const [password, setPassword] = useState("")
  const create = useMutation({
    mutationFn: () => adminCreateUser({ username, email, password }),
    onSuccess: () => {
      setUsername("")
      setEmail("")
      setPassword("")
      notifySuccess(t("users.created"))
      return client.invalidateQueries({ queryKey: ["admin", "users"] })
    },
  })
  const columns: DataTableColumn<AdminUser>[] = [
    { id: "username", header: t("auth.username"), cell: (u) => u.username },
    { id: "email", header: t("auth.email"), cell: (u) => u.email },
    {
      id: "role",
      header: t("users.role"),
      cell: (u) =>
        u.role === "admin" ? t("users.admin") : t("users.normal"),
    },
    {
      id: "status",
      header: t("users.status"),
      cell: (u) =>
        u.status === 1 ? (
          <StatusBadge tone="success">{t("users.enabled")}</StatusBadge>
        ) : (
          <StatusBadge tone="destructive">{t("users.disabled")}</StatusBadge>
        ),
    },
    {
      id: "createdAt",
      header: t("users.createdAt"),
      cell: (u) => u.createdAt,
    },
  ]
  return (
    <ConfigurationLayout title={t("users.title")}>
      <FieldDescription className="text-ui">
        {t("users.description")}
      </FieldDescription>
      <DataTable
        caption={t("users.title")}
        columns={columns}
        getRowId={(u) => String(u.userId)}
        result={
          users.isError
            ? { state: "error", error: users.error, rows: users.data }
            : users.isPending
              ? { state: "loading" }
              : { state: "ready", rows: users.data }
        }
        empty={
          <ListEmpty
            filtered={false}
            title={t("users.empty")}
            noMatchTitle=""
            onClearFilters={() => {}}
          />
        }
        onRetry={() => void users.refetch()}
      />
      <form
        className="flex max-w-md flex-col gap-3"
        onSubmit={(e) => {
          e.preventDefault()
          create.mutate()
        }}
      >
        <div className="flex flex-col gap-1.5">
          <Label htmlFor="new-username">{t("auth.username")}</Label>
          <Input
            id="new-username"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            required
          />
        </div>
        <div className="flex flex-col gap-1.5">
          <Label htmlFor="new-email">{t("auth.email")}</Label>
          <Input
            id="new-email"
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            required
          />
        </div>
        <div className="flex flex-col gap-1.5">
          <Label htmlFor="new-password">{t("auth.password")}</Label>
          <Input
            id="new-password"
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
          />
        </div>
        {create.isError && <RequestError error={create.error} />}
        <Button type="submit" disabled={create.isPending} className="self-start">
          {create.isPending ? t("users.creating") : t("users.create")}
        </Button>
      </form>
    </ConfigurationLayout>
  )
}

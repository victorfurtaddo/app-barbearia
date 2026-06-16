import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Input } from "@/components/ui/input";

export default function LoginPage() {
  return (
    <main className="flex min-h-screen items-center justify-center p-4">
      <Card className="w-full max-w-sm">
        <h1 className="mb-1 text-xl font-semibold">Entrar</h1>
        <p className="mb-4 text-sm text-slate-500">Autenticacao real entra na proxima etapa.</p>
        <div className="space-y-3">
          <Input placeholder="E-mail" />
          <Input placeholder="Senha" type="password" />
          <Button className="w-full">Acessar dashboard</Button>
        </div>
      </Card>
    </main>
  );
}


import { useState, type FormEvent } from "react";
import Can from "../../../authorization/Can";
import { getErrorMessage } from "../../../api/error";
import Input from "../../../components/form/input/InputField";
import TextArea from "../../../components/form/input/TextArea";
import Button from "../../../components/ui/button/Button";
import { Table, TableHeader, TableBody, TableRow, TableCell } from "../../../components/ui/table";
import TablePagination from "../../../components/tables/TablePagination";
import PageMeta from "../../../components/common/PageMeta";
import { itemPermissions } from "../permissions";
import { createItem } from "../service";
import useItemList from "../hooks/useItemList";
export default function ItemListPage() {
  const [page, setPage] = useState(1);
  const [size, setSize] = useState(20);
  const [heading, setHeading] = useState("");
  const [body, setBody] = useState("");
  const [saving, setSaving] = useState(false);
  const [saveError, setSaveError] = useState("");
  const { result, loading, error, reload } = useItemList(page, size);
  async function submit(event: FormEvent) {
    event.preventDefault(); setSaveError(""); setSaving(true);
    try {
      await createItem({ name: heading, description: body });
      setHeading(""); setBody(""); setPage(1); reload();
    } catch (error) { setSaveError(getErrorMessage(error)); }
    finally { setSaving(false); }
  }
  return (
    <div className="space-y-6 text-gray-800 dark:text-gray-200">
      <PageMeta title="Items" description="Item examples" />
      <h1 className="text-2xl font-semibold">Items</h1>
      <Can permission={itemPermissions.create}>
        <form onSubmit={submit} className="space-y-4 rounded-xl border border-gray-200 bg-white p-6 dark:border-gray-800 dark:bg-gray-900">
          <h2 className="font-medium">Create item</h2>
          <label className="block space-y-2"><span>Name</span><Input value={heading} onChange={event => setHeading(event.target.value)} disabled={saving} /></label>
          <label className="block space-y-2"><span>Description</span><TextArea value={body} onChange={setBody} disabled={saving} /></label>
          {saveError && <p role="alert" className="text-error-500">{saveError}</p>}
          <Button type="submit" disabled={saving || !heading.trim() || Array.from(heading).length > 150 || Array.from(body).length > 1000}>{saving ? "Saving..." : "Create"}</Button>
        </form>
      </Can>
      <section className="space-y-4 rounded-xl border border-gray-200 bg-white p-6 dark:border-gray-800 dark:bg-gray-900">
        <Button variant="outline" onClick={reload} disabled={loading}>Refresh</Button>
        {loading && <p role="status">Loading...</p>}
        {error && <p role="alert" className="text-error-500">{error}</p>}
        {!loading && !error && result?.contents.length === 0 && <p>No items yet.</p>}
        {result && result.contents.length > 0 && <>
          <div className="overflow-x-auto"><Table>
            <TableHeader><TableRow><TableCell isHeader className="p-3 text-left">Name</TableCell><TableCell isHeader className="p-3 text-left">Description</TableCell></TableRow></TableHeader>
            <TableBody>{result.contents.map(row => <TableRow key={row.id}><TableCell className="p-3">{row.name}</TableCell><TableCell className="p-3 whitespace-pre-wrap">{row.description}</TableCell></TableRow>)}</TableBody>
          </Table></div>
          <TablePagination page={page} pageSize={size} totalElements={result.totalElements} totalPages={result.totalPages} itemLabel="items" onPageChange={setPage} onPageSizeChange={value => { setSize(value); setPage(1); }} />
        </>}
      </section>
    </div>
  );
}

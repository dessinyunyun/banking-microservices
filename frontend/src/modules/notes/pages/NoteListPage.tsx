import { useState, type FormEvent } from "react";
import Can from "../../../authorization/Can";
import { getErrorMessage } from "../../../api/error";
import Input from "../../../components/form/input/InputField";
import TextArea from "../../../components/form/input/TextArea";
import Button from "../../../components/ui/button/Button";
import { Table, TableHeader, TableBody, TableRow, TableCell } from "../../../components/ui/table";
import TablePagination from "../../../components/tables/TablePagination";
import PageMeta from "../../../components/common/PageMeta";
import { notePermissions } from "../permissions";
import { createNote } from "../service";
import useNoteList from "../hooks/useNoteList";
export default function NoteListPage() {
  const [page, setPage] = useState(1);
  const [size, setSize] = useState(20);
  const [heading, setHeading] = useState("");
  const [body, setBody] = useState("");
  const [saving, setSaving] = useState(false);
  const [saveError, setSaveError] = useState("");
  const { result, loading, error, reload } = useNoteList(page, size);
  async function submit(event: FormEvent) {
    event.preventDefault(); setSaveError(""); setSaving(true);
    try {
      await createNote({ title: heading, content: body });
      setHeading(""); setBody(""); setPage(1); reload();
    } catch (error) { setSaveError(getErrorMessage(error)); }
    finally { setSaving(false); }
  }
  return (
    <div className="space-y-6 text-gray-800 dark:text-gray-200">
      <PageMeta title="Notes" description="Note examples" />
      <h1 className="text-2xl font-semibold">Notes</h1>
      <Can permission={notePermissions.create}>
        <form onSubmit={submit} className="space-y-4 rounded-xl border border-gray-200 bg-white p-6 dark:border-gray-800 dark:bg-gray-900">
          <h2 className="font-medium">Create note</h2>
          <label className="block space-y-2"><span>Title</span><Input value={heading} onChange={event => setHeading(event.target.value)} disabled={saving} /></label>
          <label className="block space-y-2"><span>Content</span><TextArea value={body} onChange={setBody} disabled={saving} /></label>
          {saveError && <p role="alert" className="text-error-500">{saveError}</p>}
          <Button type="submit" disabled={saving || !heading.trim() || Array.from(heading).length > 150 || Array.from(body).length > 1000}>{saving ? "Saving..." : "Create"}</Button>
        </form>
      </Can>
      <section className="space-y-4 rounded-xl border border-gray-200 bg-white p-6 dark:border-gray-800 dark:bg-gray-900">
        <Button variant="outline" onClick={reload} disabled={loading}>Refresh</Button>
        {loading && <p role="status">Loading...</p>}
        {error && <p role="alert" className="text-error-500">{error}</p>}
        {!loading && !error && result?.contents.length === 0 && <p>No notes yet.</p>}
        {result && result.contents.length > 0 && <>
          <div className="overflow-x-auto"><Table>
            <TableHeader><TableRow><TableCell isHeader className="p-3 text-left">Title</TableCell><TableCell isHeader className="p-3 text-left">Content</TableCell></TableRow></TableHeader>
            <TableBody>{result.contents.map(row => <TableRow key={row.id}><TableCell className="p-3">{row.title}</TableCell><TableCell className="p-3 whitespace-pre-wrap">{row.content}</TableCell></TableRow>)}</TableBody>
          </Table></div>
          <TablePagination page={page} pageSize={size} totalElements={result.totalElements} totalPages={result.totalPages} itemLabel="notes" onPageChange={setPage} onPageSizeChange={value => { setSize(value); setPage(1); }} />
        </>}
      </section>
    </div>
  );
}

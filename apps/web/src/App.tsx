import { useEffect, useState } from 'react'
import { CheckCircle2, Circle, Clock3, Plus, Layers3, Users, FolderKanban } from 'lucide-react'

type Task = { id: number; title: string; description: string; status: string }
const API = 'http://localhost:8080'
const TENANT = 'demo'

export default function App() {
  const [tasks, setTasks] = useState<Task[]>([])
  const [title, setTitle] = useState('')
  const [description, setDescription] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)

  async function loadTasks() {
    try {
      const res = await fetch(`${API}/api/v1/tasks`, { headers: { 'X-Tenant-ID': TENANT } })
      if (!res.ok) throw new Error(await res.text())
      setTasks(await res.json())
      setError('')
    } catch (e) { setError(e instanceof Error ? e.message : 'Could not load tasks') }
    finally { setLoading(false) }
  }
  useEffect(() => { void loadTasks() }, [])

  async function addTask(e: React.FormEvent) {
    e.preventDefault()
    if (!title.trim()) return
    try {
      const res = await fetch(`${API}/api/v1/tasks`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'X-Tenant-ID': TENANT },
        body: JSON.stringify({ title, description })
      })
      if (!res.ok) throw new Error(await res.text())
      setTitle(''); setDescription('')
      await loadTasks()
    } catch (e) { setError(e instanceof Error ? e.message : 'Could not create task') }
  }

  const done = tasks.filter(t => t.status === 'done').length
  return <div className="shell">
    <aside className="sidebar">
      <div className="brand"><div className="brand-icon"><Layers3 size={21}/></div><span>Flow<span className="brand-light">Board</span></span></div>
      <div className="nav-label">WORKSPACE</div>
      <div className="nav active"><FolderKanban size={18}/> Overview</div>
      <div className="nav"><Users size={18}/> Team <span className="soon">Soon</span></div>
      <div className="nav"><CheckCircle2 size={18}/> Tasks</div>
      <div className="side-bottom"><div className="avatar">D</div><div><b>Demo workspace</b><small>Portfolio environment</small></div></div>
    </aside>
    <main className="main">
      <header><div><div className="eyebrow">WORKSPACE / OVERVIEW</div><h1>Good morning 👋</h1><p className="muted">Here's what's happening in your workspace.</p></div><div className="workspace-pill"><span className="green-dot"/> Demo organization</div></header>
      <section className="stats">
        <div className="stat"><span className="stat-icon purple"><FolderKanban size={19}/></span><div><small>Total tasks</small><strong>{tasks.length}</strong><em>Across this workspace</em></div></div>
        <div className="stat"><span className="stat-icon orange"><Clock3 size={19}/></span><div><small>In progress</small><strong>{tasks.filter(t=>t.status==='in_progress').length}</strong><em>Currently active</em></div></div>
        <div className="stat"><span className="stat-icon green"><CheckCircle2 size={19}/></span><div><small>Completed</small><strong>{done}</strong><em>Marked as done</em></div></div>
      </section>
      <section className="content-grid">
        <div className="panel tasks-panel">
          <div className="panel-head"><div><h2>Tasks</h2><p className="muted">Manage work for your organization</p></div><span className="count">{tasks.length} total</span></div>
          {error && <div className="error">{error}</div>}
          {loading ? <p className="muted">Loading tasks…</p> : tasks.length === 0 ? <div className="empty"><CheckCircle2 size={30}/><b>No tasks yet</b><span>Create your first task using the form.</span></div> :
            <div className="task-list">{tasks.map(t=><div className="task-row" key={t.id}><span className="task-check">{t.status==='done'?<CheckCircle2/>:<Circle/>}</span><div className="task-copy"><b>{t.title}</b><small>{t.description || 'No description'}</small></div><span className={`status ${t.status}`}>{t.status.replace('_',' ')}</span></div>)}</div>}
        </div>
        <div className="panel create-panel"><div className="panel-head"><div><h2>Quick task</h2><p className="muted">Add work to your workspace</p></div><span className="plus"><Plus size={18}/></span></div>
          <form onSubmit={addTask}><label>Task title</label><input value={title} onChange={e=>setTitle(e.target.value)} placeholder="e.g. Prepare sprint review" maxLength={160}/><label>Description</label><textarea value={description} onChange={e=>setDescription(e.target.value)} placeholder="Add a few details…" rows={4}/><button disabled={!title.trim()}><Plus size={17}/> Create task</button></form>
          <div className="tip"><b>Demo note</b><span>Tasks are saved in PostgreSQL and scoped to the demo tenant.</span></div>
        </div>
      </section>
      <footer>FlowBoard · Enterprise Workflow Management Platform <span>Personal portfolio MVP</span></footer>
    </main>
  </div>
}

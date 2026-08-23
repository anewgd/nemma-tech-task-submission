import { useState } from 'react'
import type { Report } from './types'
import { ReportForm } from './components/ReportForm'
import { ReportsList } from './components/ReportsList'
import { MatchPanel } from './components/MatchPanel'
import { SearchIcon, PlusIcon, ClipboardIcon } from './components/Icons'

type Tab = 'report' | 'browse'

export default function App() {
  const [activeTab, setActiveTab] = useState<Tab>('browse')
  const [selectedReport, setSelectedReport] = useState<Report | null>(null)
  const [refreshTrigger, setRefreshTrigger] = useState(0)

  function handleViewMatches(report: Report) {
    setSelectedReport(report)
    // On mobile, scroll to top so match panel is visible
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }

  function handleReportCreated() {
    setRefreshTrigger(n => n + 1)
    setActiveTab('browse')
  }

  return (
    <div className="app">
      {/* Header */}
      <header className="app-header">
        <div className="app-logo">
          <div className="app-logo-icon">
            <SearchIcon size={20} />
          </div>
          <span className="app-logo-text">LostFound</span>
        </div>

        <nav className="app-nav" aria-label="Main navigation">
          <button
            id="nav-browse"
            className={`nav-tab ${activeTab === 'browse' ? 'active' : ''}`}
            onClick={() => setActiveTab('browse')}
          >
            <ClipboardIcon size={16} />
            Browse Reports
          </button>
          <button
            id="nav-report"
            className={`nav-tab ${activeTab === 'report' ? 'active' : ''}`}
            onClick={() => setActiveTab('report')}
          >
            <PlusIcon size={16} />
            Submit Report
          </button>
        </nav>
      </header>

      {/* Main content */}
      <main className="app-main">
        {activeTab === 'report' ? (
          <div style={{ maxWidth: '600px', margin: '0 auto' }}>
            <ReportForm onCreated={handleReportCreated} />
          </div>
        ) : (
          <div className={selectedReport ? 'two-col' : ''}>
            {/* Reports list always shown on browse tab */}
            <ReportsList
              onViewMatches={handleViewMatches}
              refreshTrigger={refreshTrigger}
            />

            {/* Match panel shown when a report is selected */}
            {selectedReport && (
              <div style={{ position: 'sticky', top: '100px' }}>
                <MatchPanel
                  report={selectedReport}
                  onClose={() => setSelectedReport(null)}
                />
              </div>
            )}
          </div>
        )}
      </main>
    </div>
  )
}

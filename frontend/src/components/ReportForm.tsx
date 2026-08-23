import { useState } from 'react'
import { api } from '../api/client'
import type { CreateReportPayload, ReportType, APIError } from '../types'
import {
  SearchIcon,
  PackageIcon,
  ClipboardIcon,
  CheckIcon,
  AlertIcon,
} from './Icons'

const CATEGORIES = [
  'backpack', 'bag', 'electronics', 'keys', 'wallet',
  'cards', 'clothing', 'books', 'stationery', 'jewelry', 'other',
]

const LOCATIONS = [
  'library', 'cafeteria', 'coffee shop', 'lecture hall', 'gym',
  'football field', 'dorms', 'bus stop', 'admin building', 'other',
]

const COLORS = [
  'black', 'dark', 'gray', 'grey', 'white', 'brown',
  'red', 'blue', 'navy', 'green', 'yellow', 'purple', 'pink', 'multi',
]

interface FormErrors {
  [key: string]: string
}

interface ReportFormProps {
  onCreated: () => void
}

export function ReportForm({ onCreated }: ReportFormProps) {
  const [type, setType] = useState<ReportType>('lost')
  const [title, setTitle] = useState('')
  const [description, setDescription] = useState('')
  const [category, setCategory] = useState('')
  const [color, setColor] = useState('')
  const [location, setLocation] = useState('')
  const [occurredAt, setOccurredAt] = useState('')
  const [errors, setErrors] = useState<FormErrors>({})
  const [submitting, setSubmitting] = useState(false)
  const [success, setSuccess] = useState(false)
  const [apiError, setApiError] = useState('')

  function validate(): boolean {
    const newErrors: FormErrors = {}
    if (!title.trim()) newErrors.title = 'Title is required'
    if (!category) newErrors.category = 'Category is required'
    if (!location) newErrors.location = 'Location is required'
    if (!occurredAt) newErrors.occurred_at = 'Date & time is required'
    setErrors(newErrors)
    return Object.keys(newErrors).length === 0
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    setApiError('')
    setSuccess(false)
    if (!validate()) return

    setSubmitting(true)
    try {
      const payload: CreateReportPayload = {
        type,
        title: title.trim(),
        category,
        location,
        occurred_at: new Date(occurredAt).toISOString(),
      }
      if (description.trim()) payload.description = description.trim()
      if (color) payload.color = color

      await api.createReport(payload)
      setSuccess(true)
      // Reset form
      setTitle('')
      setDescription('')
      setCategory('')
      setColor('')
      setLocation('')
      setOccurredAt('')
      setErrors({})
      onCreated()
      setTimeout(() => setSuccess(false), 4000)
    } catch (err) {
      const apiErr = err as APIError
      if (apiErr?.error?.details) {
        setErrors(apiErr.error.details)
      } else {
        setApiError(apiErr?.error?.message ?? 'Failed to submit report. Please try again.')
      }
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="card card-elevated">
      <div className="section-header">
        <h2 className="section-title">
          <ClipboardIcon size={20} />
          <span>Submit Report</span>
        </h2>
        <p className="section-subtitle">Describe the lost or found item</p>
      </div>

      <form onSubmit={handleSubmit} className="form" noValidate>
        {/* Type toggle */}
        <div className="form-group">
          <label className="form-label">Report Type <span className="required">*</span></label>
          <div className="type-toggle">
            <button
              type="button"
              id="type-lost"
              className={`type-toggle-btn ${type === 'lost' ? 'active-lost' : ''}`}
              onClick={() => setType('lost')}
              aria-pressed={type === 'lost'}
            >
              <SearchIcon size={22} className="toggle-icon" />
              <span>I Lost Something</span>
            </button>
            <button
              type="button"
              id="type-found"
              className={`type-toggle-btn ${type === 'found' ? 'active-found' : ''}`}
              onClick={() => setType('found')}
              aria-pressed={type === 'found'}
            >
              <PackageIcon size={22} className="toggle-icon" />
              <span>I Found Something</span>
            </button>
          </div>
        </div>

        {/* Title */}
        <div className="form-group">
          <label htmlFor="title" className="form-label">
            Title <span className="required">*</span>
          </label>
          <input
            id="title"
            type="text"
            className={`form-input ${errors.title ? 'error' : ''}`}
            placeholder="e.g. Black backpack with laptop charger"
            value={title}
            onChange={e => setTitle(e.target.value)}
            maxLength={200}
          />
          {errors.title && (
            <span className="form-error">
              <AlertIcon size={14} />
              {errors.title}
            </span>
          )}
        </div>

        {/* Description */}
        <div className="form-group">
          <label htmlFor="description" className="form-label">Description</label>
          <textarea
            id="description"
            className="form-textarea"
            placeholder="Any extra details that might help identify the item…"
            value={description}
            onChange={e => setDescription(e.target.value)}
            maxLength={2000}
          />
        </div>

        <div className="form-row">
          {/* Category */}
          <div className="form-group">
            <label htmlFor="category" className="form-label">
              Category <span className="required">*</span>
            </label>
            <select
              id="category"
              className={`form-select ${errors.category ? 'error' : ''}`}
              value={category}
              onChange={e => setCategory(e.target.value)}
            >
              <option value="">Select category…</option>
              {CATEGORIES.map(c => (
                <option key={c} value={c}>{c}</option>
              ))}
            </select>
            {errors.category && (
              <span className="form-error">
                <AlertIcon size={14} />
                {errors.category}
              </span>
            )}
          </div>

          {/* Color */}
          <div className="form-group">
            <label htmlFor="color" className="form-label">Color</label>
            <select
              id="color"
              className="form-select"
              value={color}
              onChange={e => setColor(e.target.value)}
            >
              <option value="">Unknown / not specified</option>
              {COLORS.map(c => (
                <option key={c} value={c}>{c}</option>
              ))}
            </select>
          </div>
        </div>

        <div className="form-row">
          {/* Location */}
          <div className="form-group">
            <label htmlFor="location" className="form-label">
              Location <span className="required">*</span>
            </label>
            <select
              id="location"
              className={`form-select ${errors.location ? 'error' : ''}`}
              value={location}
              onChange={e => setLocation(e.target.value)}
            >
              <option value="">Select location…</option>
              {LOCATIONS.map(l => (
                <option key={l} value={l}>{l}</option>
              ))}
            </select>
            {errors.location && (
              <span className="form-error">
                <AlertIcon size={14} />
                {errors.location}
              </span>
            )}
          </div>

          {/* Date & time */}
          <div className="form-group">
            <label htmlFor="occurred-at" className="form-label">
              Date & Time <span className="required">*</span>
            </label>
            <input
              id="occurred-at"
              type="datetime-local"
              className={`form-input ${errors.occurred_at ? 'error' : ''}`}
              value={occurredAt}
              onChange={e => setOccurredAt(e.target.value)}
            />
            {errors.occurred_at && (
              <span className="form-error">
                <AlertIcon size={14} />
                {errors.occurred_at}
              </span>
            )}
          </div>
        </div>

        {/* API error */}
        {apiError && (
          <div className="error-state" role="alert">
            <AlertIcon size={16} />
            <span>{apiError}</span>
          </div>
        )}

        {/* Success */}
        {success && (
          <div className="success-banner" role="status">
            <CheckIcon size={16} />
            <span>Report submitted successfully! It's now visible in the reports list.</span>
          </div>
        )}

        <button
          type="submit"
          id="submit-report"
          className="btn btn-primary"
          disabled={submitting}
        >
          {submitting ? (
            <>
              <span className="spinner" style={{ borderColor: 'rgba(255,255,255,0.2)', borderTopColor: '#fff' }} />
              Submitting…
            </>
          ) : (
            <>
              <CheckIcon size={16} />
              Submit Report
            </>
          )}
        </button>
      </form>
    </div>
  )
}

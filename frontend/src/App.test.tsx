import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import '@testing-library/jest-dom';
import App from './App';
import * as api from './api';

// Mock the api module
vi.mock('./api', () => ({
  api: {
    getEmployees: vi.fn(),
    getShifts: vi.fn(),
    createEmployee: vi.fn(),
    createShift: vi.fn(),
    deleteShift: vi.fn(),
  },
}));

describe('App', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('renders the app title', async () => {
    vi.mocked(api.api.getEmployees).mockResolvedValue([]);
    vi.mocked(api.api.getShifts).mockResolvedValue([]);

    render(<App />);

    await waitFor(() => {
      expect(screen.getByText('シフト管理アプリ')).toBeInTheDocument();
    });
  });

  it('displays employees when loaded', async () => {
    const mockEmployees = [
      { id: '1', name: '田中太郎' },
      { id: '2', name: '佐藤花子' },
    ];

    vi.mocked(api.api.getEmployees).mockResolvedValue(mockEmployees);
    vi.mocked(api.api.getShifts).mockResolvedValue([]);

    render(<App />);

    await waitFor(() => {
      expect(screen.getByText(/従業員一覧 \(2名\)/)).toBeInTheDocument();
    });

    // Use getAllByText since names appear in both employee list and select dropdown
    expect(screen.getAllByText('田中太郎').length).toBeGreaterThan(0);
    expect(screen.getAllByText('佐藤花子').length).toBeGreaterThan(0);
  });

  it('displays shifts when loaded', async () => {
    const mockEmployees = [{ id: '1', name: '田中太郎' }];
    const mockShifts = [
      {
        id: 'shift-1',
        employee_id: '1',
        date: '2025-11-05T00:00:00Z',
        start_time: '09:00',
        end_time: '17:00',
        position: 'レジ',
      },
    ];

    vi.mocked(api.api.getEmployees).mockResolvedValue(mockEmployees);
    vi.mocked(api.api.getShifts).mockResolvedValue(mockShifts);

    render(<App />);

    await waitFor(() => {
      expect(screen.getByText(/シフト一覧 \(1件\)/)).toBeInTheDocument();
    });

    // Employee name appears in multiple places, shift details appear once
    expect(screen.getAllByText('田中太郎').length).toBeGreaterThan(0);
    expect(screen.getByText(/時間: 09:00/)).toBeInTheDocument();
    expect(screen.getByText(/ポジション: レジ/)).toBeInTheDocument();
  });

  it('shows loading state initially', () => {
    vi.mocked(api.api.getEmployees).mockImplementation(
      () => new Promise(() => {})
    );
    vi.mocked(api.api.getShifts).mockImplementation(
      () => new Promise(() => {})
    );

    render(<App />);
    expect(screen.getByText('読み込み中...')).toBeInTheDocument();
  });
});

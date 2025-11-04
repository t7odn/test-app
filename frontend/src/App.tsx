import { useState, useEffect } from 'react';
import { Employee, Shift, ShiftRequest } from './types';
import { api } from './api';
import './App.css';

function App() {
  const [employees, setEmployees] = useState<Employee[]>([]);
  const [shifts, setShifts] = useState<Shift[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // Form state
  const [newEmployeeName, setNewEmployeeName] = useState('');
  const [shiftForm, setShiftForm] = useState<ShiftRequest>({
    employee_id: '',
    date: '',
    start_time: '09:00',
    end_time: '17:00',
    position: 'レジ',
  });

  useEffect(() => {
    loadData();
  }, []);

  const loadData = async () => {
    try {
      setLoading(true);
      const [employeesData, shiftsData] = await Promise.all([
        api.getEmployees(),
        api.getShifts(),
      ]);
      setEmployees(employeesData);
      setShifts(shiftsData);
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : '読み込みに失敗しました');
    } finally {
      setLoading(false);
    }
  };

  const handleCreateEmployee = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!newEmployeeName.trim()) return;

    try {
      await api.createEmployee(newEmployeeName);
      setNewEmployeeName('');
      loadData();
    } catch (err) {
      setError(err instanceof Error ? err.message : '従業員の作成に失敗しました');
    }
  };

  const handleCreateShift = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!shiftForm.employee_id || !shiftForm.date) {
      setError('従業員と日付を選択してください');
      return;
    }

    try {
      await api.createShift(shiftForm);
      setShiftForm({
        employee_id: '',
        date: '',
        start_time: '09:00',
        end_time: '17:00',
        position: 'レジ',
      });
      loadData();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'シフトの作成に失敗しました');
    }
  };

  const handleDeleteShift = async (id: string) => {
    if (!confirm('このシフトを削除しますか?')) return;

    try {
      await api.deleteShift(id);
      loadData();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'シフトの削除に失敗しました');
    }
  };

  const getEmployeeName = (employeeId: string) => {
    const employee = employees.find((e) => e.id === employeeId);
    return employee?.name || '不明';
  };

  if (loading) {
    return <div className="container">読み込み中...</div>;
  }

  return (
    <div className="container">
      <h1>シフト管理アプリ</h1>

      {error && (
        <div className="error" onClick={() => setError(null)}>
          {error}
        </div>
      )}

      <div className="section">
        <h2>従業員を追加</h2>
        <form onSubmit={handleCreateEmployee}>
          <input
            type="text"
            placeholder="従業員名"
            value={newEmployeeName}
            onChange={(e) => setNewEmployeeName(e.target.value)}
          />
          <button type="submit">追加</button>
        </form>

        <div className="employee-list">
          <h3>従業員一覧 ({employees.length}名)</h3>
          <ul>
            {employees.map((emp) => (
              <li key={emp.id}>{emp.name}</li>
            ))}
          </ul>
        </div>
      </div>

      <div className="section">
        <h2>シフトを作成</h2>
        <form onSubmit={handleCreateShift} className="shift-form">
          <select
            value={shiftForm.employee_id}
            onChange={(e) =>
              setShiftForm({ ...shiftForm, employee_id: e.target.value })
            }
          >
            <option value="">従業員を選択</option>
            {employees.map((emp) => (
              <option key={emp.id} value={emp.id}>
                {emp.name}
              </option>
            ))}
          </select>

          <input
            type="date"
            value={shiftForm.date}
            onChange={(e) =>
              setShiftForm({ ...shiftForm, date: e.target.value })
            }
          />

          <input
            type="time"
            value={shiftForm.start_time}
            onChange={(e) =>
              setShiftForm({ ...shiftForm, start_time: e.target.value })
            }
          />

          <input
            type="time"
            value={shiftForm.end_time}
            onChange={(e) =>
              setShiftForm({ ...shiftForm, end_time: e.target.value })
            }
          />

          <select
            value={shiftForm.position}
            onChange={(e) =>
              setShiftForm({ ...shiftForm, position: e.target.value })
            }
          >
            <option value="レジ">レジ</option>
            <option value="ホール">ホール</option>
            <option value="キッチン">キッチン</option>
          </select>

          <button type="submit">シフトを作成</button>
        </form>
      </div>

      <div className="section">
        <h2>シフト一覧 ({shifts.length}件)</h2>
        <div className="shifts-grid">
          {shifts.map((shift) => (
            <div key={shift.id} className="shift-card">
              <div className="shift-header">
                <strong>{getEmployeeName(shift.employee_id)}</strong>
                <button
                  className="delete-btn"
                  onClick={() => handleDeleteShift(shift.id)}
                >
                  削除
                </button>
              </div>
              <div className="shift-details">
                <div>日付: {new Date(shift.date).toLocaleDateString('ja-JP')}</div>
                <div>時間: {shift.start_time} - {shift.end_time}</div>
                <div>ポジション: {shift.position}</div>
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}

export default App;

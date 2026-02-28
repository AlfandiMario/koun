function app() {
  return {
    // State
    needsSetup: false,
    authenticated: false,
    page: 'home',
    password: '',
    setupPassword: '',
    loginError: '',
    currentMonth: '',
    dashboard: { totalBalance: 0, wallets: [], monthlyIncome: 0, monthlyExpense: 0, monthlyNet: 0, recentTxns: [] },
    categories: [],
    summaryMonth: '',
    summaryData: { totalIncome: 0, totalExpense: 0, net: 0, byCategory: [] },
    netWorth: { totalCash: 0, totalAssets: 0, grandTotal: 0, assets: [] },
    txnForm: { type: 'expense', amount: '', categoryId: '', walletId: '', fromWalletId: '', toWalletId: '', date: '', description: '', note: '' },
    txnError: '',

    async init() {
      this.currentMonth = new Date().toLocaleDateString('en-US', { month: 'short', year: 'numeric' });
      this.summaryMonth = new Date().toISOString().slice(0, 7);
      this.txnForm.date = new Date().toISOString().slice(0, 10);

      const res = await fetch('/api/auth/check');
      const data = await res.json();
      this.needsSetup = data.needsSetup;

      if (!this.needsSetup) {
        await this.checkAuth();
      }
    },

    async checkAuth() {
      const res = await fetch('/api/dashboard');
      if (res.ok) {
        this.authenticated = true;
        await this.loadDashboard();
        await this.loadCategories();
      }
    },

    async setup() {
      const res = await fetch('/api/setup', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ password: this.setupPassword }),
      });
      if (res.ok) {
        this.needsSetup = false;
      }
    },

    async login() {
      this.loginError = '';
      const res = await fetch('/api/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ password: this.password }),
      });
      if (res.ok) {
        this.authenticated = true;
        this.password = '';
        await this.loadDashboard();
        await this.loadCategories();
      } else {
        this.loginError = 'Invalid password';
      }
    },

    async loadDashboard() {
      const res = await fetch('/api/dashboard');
      if (res.ok) {
        this.dashboard = await res.json();
      }
    },

    async loadCategories() {
      const res = await fetch('/api/categories');
      if (res.ok) {
        this.categories = await res.json();
      }
    },

    async loadSummary() {
      const res = await fetch(`/api/summary?month=${this.summaryMonth}`);
      if (res.ok) {
        this.summaryData = await res.json();
      }
    },

    async loadNetWorth() {
      const res = await fetch('/api/net-worth');
      if (res.ok) {
        this.netWorth = await res.json();
      }
    },

    filteredCategories() {
      return this.categories.filter(c => c.Type === this.txnForm.type);
    },

    async saveTxn() {
      this.txnError = '';
      try {
        let res;
        if (this.txnForm.type === 'transfer') {
          res = await fetch('/api/txns/transfer', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
              amount: this.txnForm.amount,
              fromWalletId: this.txnForm.fromWalletId,
              toWalletId: this.txnForm.toWalletId,
              date: this.txnForm.date,
              description: this.txnForm.description || 'Transfer',
              note: this.txnForm.note,
            }),
          });
        } else {
          res = await fetch('/api/txns', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
              type: this.txnForm.type,
              amount: this.txnForm.amount,
              categoryId: this.txnForm.categoryId,
              walletId: this.txnForm.walletId,
              date: this.txnForm.date,
              description: this.txnForm.description,
              note: this.txnForm.note,
            }),
          });
        }

        if (res.ok) {
          // Reset form
          this.txnForm = { type: 'expense', amount: '', categoryId: '', walletId: this.txnForm.walletId, fromWalletId: '', toWalletId: '', date: new Date().toISOString().slice(0, 10), description: '', note: '' };
          this.navigate('home');
        } else {
          const err = await res.json();
          this.txnError = err.error || 'Failed to save';
        }
      } catch (e) {
        this.txnError = 'Network error';
      }
    },

    navigate(p) {
      this.page = p;
      if (p === 'home') this.loadDashboard();
      if (p === 'summary') this.loadSummary();
      if (p === 'assets') this.loadNetWorth();
    },

    prevMonth() {
      const d = new Date(this.summaryMonth + '-01');
      d.setMonth(d.getMonth() - 1);
      this.summaryMonth = d.toISOString().slice(0, 7);
      this.loadSummary();
    },

    nextMonth() {
      const d = new Date(this.summaryMonth + '-01');
      d.setMonth(d.getMonth() + 1);
      this.summaryMonth = d.toISOString().slice(0, 7);
      this.loadSummary();
    },

    formatRp(n) {
      if (n == null) return 'Rp 0';
      return 'Rp ' + Math.abs(n).toLocaleString('id-ID');
    },

    formatRpShort(n) {
      if (n == null) return '0';
      const abs = Math.abs(n);
      if (abs >= 1_000_000) return (abs / 1_000_000).toFixed(1).replace(/\.0$/, '') + 'M';
      if (abs >= 1_000) return (abs / 1_000).toFixed(1).replace(/\.0$/, '') + 'K';
      return abs.toLocaleString('id-ID');
    },

    formatDate(d) {
      if (!d) return '';
      return new Date(d).toLocaleDateString('en-GB', { day: 'numeric', month: 'short' });
    },
  };
}

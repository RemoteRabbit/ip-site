const state = {
    groups: new Map()
};

function parseIp(query) {
    const match = query.match(/^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})$/);
    if (!match) return null;
    
    const octets = [parseInt(match[1]), parseInt(match[2]), parseInt(match[3]), parseInt(match[4])];
    if (octets.some(o => o < 0 || o > 255)) return null;
    
    return octets;
}

function handleSearch(query) {
    const resultDiv = document.getElementById('search-result');
    
    if (!query.trim()) {
        resultDiv.innerHTML = '';
        return;
    }

    const octets = parseIp(query);
    
    if (octets) {
        const [first, second, third, fourth] = octets;
        const num = ((first << 24) | (second << 16) | (third << 8) | fourth) >>> 0;
        resultDiv.innerHTML = `Press Enter to go to <strong>${octets.join('.')}</strong> (Address #${num.toLocaleString()})`;
    } else if (/^\d{1,3}\.?/.test(query)) {
        resultDiv.innerHTML = 'Keep typing... (format: X.X.X.X)';
    } else {
        resultDiv.innerHTML = 'Invalid format. Use: X.X.X.X (0-255 each)';
    }
}

async function loadIps(first, second, startThird = 0) {
    const response = await fetch(`/api/ips?first=${first}&second=${second}&startThird=${startThird}`);
    return response.json();
}

async function toggleGroup(group) {
    const header = group.querySelector('.group-header');
    const content = group.querySelector('.group-content');
    const first = parseInt(group.dataset.first);
    const second = parseInt(group.dataset.second);
    const key = `${first}.${second}`;

    const isOpen = content.classList.contains('open');

    if (isOpen) {
        content.classList.remove('open');
        header.classList.remove('open');
    } else {
        content.classList.add('open');
        header.classList.add('open');

        if (!state.groups.has(key)) {
            state.groups.set(key, { nextThird: 0 });
            await loadMoreIps(first, second, content);
        }
    }
}

async function loadMoreIps(first, second, content) {
    const key = `${first}.${second}`;
    const groupState = state.groups.get(key);
    
    const data = await loadIps(first, second, groupState.nextThird);
    
    const oldBtn = content.querySelector('.load-more-ips');
    if (oldBtn) oldBtn.remove();

    const fragment = document.createDocumentFragment();
    for (const ip of data.ips) {
        const div = document.createElement('div');
        div.className = 'ip';
        div.id = `ip-${ip.replace(/\./g, '-')}`;
        div.textContent = ip;
        fragment.appendChild(div);
    }
    content.appendChild(fragment);

    groupState.nextThird = data.nextThird;

    if (data.hasMore) {
        const loadMore = document.createElement('div');
        loadMore.className = 'load-more-ips';
        loadMore.innerHTML = `<button>Load more (${256 - data.nextThird} segments left)</button>`;
        loadMore.querySelector('button').onclick = async (e) => {
            e.stopPropagation();
            await loadMoreIps(first, second, content);
        };
        content.appendChild(loadMore);
    }
}

async function openAndScrollTo(first, second, third, fourth) {
    const group = document.getElementById(`group-${first}-${second}`);
    if (!group) return;

    const header = group.querySelector('.group-header');
    const content = group.querySelector('.group-content');
    const key = `${first}.${second}`;

    content.classList.add('open');
    header.classList.add('open');

    if (!state.groups.has(key)) {
        state.groups.set(key, { nextThird: 0 });
    }

    const groupState = state.groups.get(key);
    while (groupState.nextThird <= third) {
        await loadMoreIps(first, second, content);
    }

    group.scrollIntoView({ behavior: 'smooth', block: 'start' });

    setTimeout(() => {
        const element = document.getElementById(`ip-${first}-${second}-${third}-${fourth}`);
        if (element) {
            element.classList.add('highlight');
            element.scrollIntoView({ behavior: 'smooth', block: 'center' });
        }
    }, 100);
}

document.addEventListener('DOMContentLoaded', () => {
    const searchInput = document.getElementById('search');
    
    searchInput.addEventListener('input', (e) => {
        handleSearch(e.target.value);
    });

    searchInput.addEventListener('keydown', (e) => {
        if (e.key === 'Enter') {
            const octets = parseIp(e.target.value);
            if (octets) {
                const [first, second, third, fourth] = octets;
                window.location.href = `/${first}/${second}.${third}.${fourth}`;
            }
        }
    });

    // Set up group click handlers
    document.querySelectorAll('.group').forEach(group => {
        const header = group.querySelector('.group-header');
        header.addEventListener('click', () => toggleGroup(group));
    });

    // Handle target IP if present
    if (window.targetIP) {
        const { first, second, third, fourth } = window.targetIP;
        openAndScrollTo(first, second, third, fourth);
    }
});

document.addEventListener('DOMContentLoaded', () => {
    const currentPath = window.location.pathname;

    const nav = document.getElementById('bottom-nav');
    if (nav) {
        const activeClasses = [
            'text-primary-600',
            'dark:text-primary-400',
            'border-primary-500',
            'dark:border-primary-700',
        ];
        const inactiveClasses = [
            'text-gray-500',
            'dark:text-gray-400',
            'border-transparent',
        ];

        nav.querySelectorAll('a.bottom-nav-link').forEach((link) => {
            const linkPath = new URL(link.href).pathname;
            const isActive =
                currentPath === linkPath ||
                (linkPath !== '/' && currentPath.startsWith(linkPath + '/'));

            const label = link.querySelector('span');

            link.classList.remove(...activeClasses, ...inactiveClasses);
            link.classList.add(...(isActive ? activeClasses : inactiveClasses));

            if (label) {
                label.classList.toggle('font-semibold', isActive);
                label.classList.toggle('font-medium', !isActive);
            }

            if (isActive) {
                link.setAttribute('aria-current', 'page');
            } else {
                link.removeAttribute('aria-current');
            }
        });
    }

    const sidebar = document.getElementById('desktop-sidebar');
    if (sidebar) {
        sidebar.querySelectorAll('a.nav-link').forEach((link) => {
            const linkPath = new URL(link.href).pathname;
            const isActive =
                currentPath === linkPath ||
                (linkPath !== '/' && currentPath.startsWith(linkPath + '/'));

            link.classList.toggle('bg-primary-700/60', isActive);
            link.classList.toggle('text-white', isActive);
            link.classList.toggle('font-semibold', isActive);

            if (isActive) {
                link.setAttribute('aria-current', 'page');
            } else {
                link.removeAttribute('aria-current');
            }
        });
    }
});

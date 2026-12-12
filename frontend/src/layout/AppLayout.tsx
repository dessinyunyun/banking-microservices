import { SidebarProvider } from "../context/SidebarContext";
import useSidebar from "../hooks/useSidebar";
import { Outlet } from "react-router";
import type { ReactNode } from "react";
import AppHeader from "./AppHeader";
import Backdrop from "./Backdrop";
import AppSidebar, {
  type SidebarBrand,
  type SidebarNavigationItem,
} from "./AppSidebar";
import ShellProvider from "./ShellProvider";
import type { BreadcrumbRoot } from "./shell-context";

interface AppLayoutProps {
  brand: SidebarBrand;
  navItems: readonly SidebarNavigationItem[];
  othersItems: readonly SidebarNavigationItem[];
  userMenu?: ReactNode;
  breadcrumbRoot: BreadcrumbRoot;
}

const LayoutContent: React.FC<AppLayoutProps> = ({
  brand,
  navItems,
  othersItems,
  userMenu,
}) => {
  const { isExpanded, isHovered, isMobileOpen } = useSidebar();

  return (
    <div className="min-h-screen xl:flex">
      <div>
        <AppSidebar
          brand={brand}
          navItems={navItems}
          othersItems={othersItems}
        />
        <Backdrop />
      </div>
      <div
        className={`flex-1 transition-all duration-300 ease-in-out ${
          isExpanded || isHovered ? "lg:ml-[290px]" : "lg:ml-[90px]"
        } ${isMobileOpen ? "ml-0" : ""}`}
      >
        <AppHeader brand={brand} userMenu={userMenu} />
        <div className="p-4 mx-auto max-w-(--breakpoint-2xl) md:p-6">
          <Outlet />
        </div>
      </div>
    </div>
  );
};

const AppLayout: React.FC<AppLayoutProps> = (props) => {
  return (
    <ShellProvider breadcrumbRoot={props.breadcrumbRoot}>
      <SidebarProvider>
        <LayoutContent {...props} />
      </SidebarProvider>
    </ShellProvider>
  );
};

export default AppLayout;

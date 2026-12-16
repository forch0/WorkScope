// @vitest-environment jsdom
import "@testing-library/jest-dom/vitest";
import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { MetricCard } from "./MetricCard";
import { EmptyState, ErrorState, LoadingState } from "./states";
import { ApiError } from "../lib/api";

describe("MetricCard", () => {
  it("renders label, value, unit and hint", () => {
    render(
      <MetricCard
        label="Median resolution"
        value={21}
        unit="hrs"
        hint="Time to resolve"
      />,
    );
    expect(screen.getByText("Median resolution")).toBeInTheDocument();
    expect(screen.getByText("21")).toBeInTheDocument();
    expect(screen.getByText("hrs")).toBeInTheDocument();
    expect(screen.getByText("Time to resolve")).toBeInTheDocument();
  });

  it("omits hint when not given", () => {
    render(<MetricCard label="Open" value={4} />);
    expect(screen.getByText("Open")).toBeInTheDocument();
    expect(screen.getByText("4")).toBeInTheDocument();
  });
});

describe("states", () => {
  it("LoadingState has status role", () => {
    render(<LoadingState label="Fetching" />);
    expect(screen.getByRole("status")).toHaveTextContent("Fetching");
  });

  it("ErrorState shows message and alert role", () => {
    render(<ErrorState error={new ApiError("forbidden", "no access", 403)} />);
    expect(screen.getByRole("alert")).toHaveTextContent("no access");
  });

  it("ErrorState handles non-Error input", () => {
    render(<ErrorState error={"wut"} />);
    expect(screen.getByRole("alert")).toHaveTextContent(
      "Something went wrong",
    );
  });

  it("EmptyState renders children", () => {
    render(<EmptyState>No rows here</EmptyState>);
    expect(screen.getByText("No rows here")).toBeInTheDocument();
  });
});
